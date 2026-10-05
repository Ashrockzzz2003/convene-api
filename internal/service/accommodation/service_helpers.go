package accommodation

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/accommodation"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/accommodation"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/userprovision"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	targetTypePool = "accommodation_pool"
	targetTypeRoom = "accommodation_room"
)

func toACLPrincipal(p authmodels.AuthenticatedPrincipal) acl.Principal {
	ms := make([]acl.Membership, 0, len(p.Memberships))
	for _, m := range p.Memberships {
		ms = append(ms, acl.Membership{
			OrgID:   m.OrgID,
			OrgSlug: m.OrgSlug,
			Role:    m.Role,
		})
	}
	return acl.Principal{
		UserID:                  p.UserID,
		IsPlatformAdministrator: p.IsPlatformAdministrator,
		IsGeneralAdmin:          p.IsGeneralAdmin,
		Memberships:             ms,
	}
}

func (s *impl) authorize(principal authmodels.AuthenticatedPrincipal, permission string, orgID *uuid.UUID) error {
	catalog := acl.Global()
	if catalog == nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL)
	}
	if !catalog.Authorize(toACLPrincipal(principal), permission, orgID) {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
	}
	return nil
}

func (s *impl) accommodationOrgID(ctx context.Context) (uuid.UUID, error) {
	org, err := s.store.GetAccommodationRepo().GetOrganizationBySlug(ctx, models.OrgSlugAccommodation)
	if err != nil {
		return uuid.Nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if org == nil {
		return uuid.Nil, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST).
			SetCustAppError(custerr.SetMessage("accommodation org not seeded"))
	}
	return org.ID, nil
}

func (s *impl) requirePool(ctx context.Context, poolID uuid.UUID) (*repo.Pool, error) {
	pool, err := s.store.GetAccommodationRepo().GetPoolByID(ctx, poolID)
	if err != nil {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if pool == nil {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	return pool, nil
}

func (s *impl) requireRoomInPool(ctx context.Context, poolID, roomID uuid.UUID) (*repo.Room, error) {
	room, err := s.store.GetAccommodationRepo().GetRoomByID(ctx, roomID)
	if err != nil {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if room == nil || room.PoolID != poolID {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	return room, nil
}

func (s *impl) enrichPool(ctx context.Context, pool *repo.Pool) (models.PoolDTO, error) {
	rooms, err := s.store.GetAccommodationRepo().ListRoomsByPoolID(ctx, pool.ID)
	if err != nil {
		return models.PoolDTO{}, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	roomDTOs := make([]models.RoomDTO, 0, len(rooms))
	capacity := 0
	allotted := 0
	for i := range rooms {
		dto, err := s.enrichRoom(ctx, &rooms[i], false)
		if err != nil {
			return models.PoolDTO{}, err
		}
		capacity += dto.Capacity
		allotted += dto.Capacity - dto.AvailableBeds
		roomDTOs = append(roomDTOs, dto)
	}
	staff, err := s.staffSummaries(ctx, targetTypePool, pool.ID)
	if err != nil {
		return models.PoolDTO{}, err
	}
	latest, err := s.latestStatus(ctx, targetTypePool, pool.ID)
	if err != nil {
		return models.PoolDTO{}, err
	}
	return models.PoolDTO{
		ID:              pool.ID,
		OrgID:           pool.OrgID,
		Name:            pool.Name,
		Location:        pool.Location,
		Status:          derivePoolStatus(capacity, allotted),
		Capacity:        capacity,
		AllottedCount:   allotted,
		LatestStatus:    latest,
		Rooms:           roomDTOs,
		StaffAllotments: staff,
		CreatedAt:       pool.CreatedAt,
		UpdatedAt:       pool.UpdatedAt,
	}, nil
}

func (s *impl) enrichRoom(ctx context.Context, room *repo.Room, withStaff bool) (models.RoomDTO, error) {
	allots, err := s.store.GetAccommodationRepo().ListActiveAllotmentsByRoomID(ctx, room.ID, nowUTC())
	if err != nil {
		return models.RoomDTO{}, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	beds := make([]models.BedAllotmentDTO, 0, len(allots))
	for i := range allots {
		beds = append(beds, mapBed(&allots[i], ""))
	}
	dto := models.RoomDTO{
		ID:               room.ID,
		PoolID:           room.PoolID,
		Number:           room.Number,
		Floor:            room.Floor,
		RoomType:         room.RoomType,
		Capacity:         room.Capacity,
		Gender:           room.Gender,
		AC:               room.AC,
		AttachedBathroom: room.AttachedBathroom,
		Sharing:          room.Capacity > 1,
		Notes:            room.Notes,
		AvailableBeds:    max(0, room.Capacity-peakOccupancy(allots)),
		Allotments:       beds,
		CreatedAt:        room.CreatedAt,
		UpdatedAt:        room.UpdatedAt,
	}
	if withStaff {
		staff, err := s.staffSummaries(ctx, targetTypeRoom, room.ID)
		if err != nil {
			return models.RoomDTO{}, err
		}
		dto.StaffAllotments = staff
		latest, err := s.latestStatus(ctx, targetTypeRoom, room.ID)
		if err != nil {
			return models.RoomDTO{}, err
		}
		dto.LatestStatus = latest
	}
	return dto, nil
}

func (s *impl) staffSummaries(ctx context.Context, targetType string, targetID uuid.UUID) ([]models.StaffAllotmentSummaryDTO, error) {
	rows, err := s.store.GetStaffAllotmentRepo().ListByTarget(ctx, targetType, targetID)
	if err != nil {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if len(rows) == 0 {
		return nil, nil
	}
	out := make([]models.StaffAllotmentSummaryDTO, 0, len(rows))
	for i := range rows {
		out = append(out, models.StaffAllotmentSummaryDTO{
			ID:          rows[i].ID,
			OrgMemberID: rows[i].OrgMemberID,
			Title:       rows[i].Title,
			Description: rows[i].Description,
			Status:      rows[i].Status,
		})
	}
	return out, nil
}

func (s *impl) latestStatus(ctx context.Context, targetType string, targetID uuid.UUID) (*models.StatusSummaryDTO, error) {
	updates, err := s.store.GetStatusUpdateRepo().ListByTarget(ctx, targetType, targetID)
	if err != nil {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if len(updates) == 0 {
		return nil, nil
	}
	u := updates[0]
	return &models.StatusSummaryDTO{
		ID:        u.ID,
		Message:   u.Message,
		Severity:  u.Severity,
		CreatedAt: u.CreatedAt,
	}, nil
}

func mapBed(a *repo.Allotment, provisional string) models.BedAllotmentDTO {
	dto := models.BedAllotmentDTO{
		ID:                         a.ID,
		RoomID:                     a.RoomID,
		UserID:                     a.UserID,
		GuestName:                  a.GuestName,
		GuestEmail:                 a.GuestEmail,
		GuestPhone:                 a.GuestPhone,
		GuestGender:                a.GuestGender,
		Status:                     a.Status,
		Source:                     a.Source,
		PartnerRef:                 a.PartnerRef,
		RegistrationTransactionIDs: a.RegistrationTransactionIDs,
		PaymentTransactionID:       a.PaymentTransactionID,
		PaymentAmount:              a.PaymentAmount,
		PaidAt:                     a.PaidAt,
		Notes:                      a.Notes,
		CheckInAt:                  a.CheckInAt,
		CheckOutAt:                 a.CheckOutAt,
		ExpiresAt:                  a.ExpiresAt,
		ConfirmedAt:                a.ConfirmedAt,
		AllottedAt:                 a.AllottedAt,
		UpdatedAt:                  a.UpdatedAt,
	}
	if dto.RegistrationTransactionIDs == nil {
		dto.RegistrationTransactionIDs = []string{}
	}
	if provisional != "" {
		dto.ProvisionalPassword = &provisional
	}
	return dto
}

func categoryOf(room *repo.Room) models.RoomCategory {
	return models.RoomCategory{
		Gender:           room.Gender,
		Sharing:          room.Capacity > 1,
		AC:               room.AC,
		AttachedBathroom: room.AttachedBathroom,
	}
}

// effectiveStatus reports a PENDING hold whose expires_at has passed as
// EXPIRED even if the lazy sweep has not rewritten the row yet.
func effectiveStatus(a *repo.Allotment, now time.Time) string {
	if a.Status == models.AllotmentStatusPending && a.ExpiresAt != nil && !a.ExpiresAt.After(now) {
		return models.AllotmentStatusExpired
	}
	return a.Status
}

func (s *impl) partnerAllocationDTO(ctx context.Context, a *repo.Allotment, provisional string, now time.Time) (models.PartnerAllocationDTO, error) {
	arepo := s.store.GetAccommodationRepo()
	room, err := arepo.GetRoomByID(ctx, a.RoomID)
	if err != nil {
		return models.PartnerAllocationDTO{}, internalErr(err)
	}
	if room == nil {
		return models.PartnerAllocationDTO{}, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST).
			SetCustAppError(custerr.SetMessage("allotted room no longer exists"))
	}
	pool, err := arepo.GetPoolByID(ctx, room.PoolID)
	if err != nil {
		return models.PartnerAllocationDTO{}, internalErr(err)
	}
	dto := models.PartnerAllocationDTO{
		ID:     a.ID,
		Status: effectiveStatus(a, now),
		Source: a.Source,
		Room: models.PartnerAllocationRoomDTO{
			ID:       room.ID,
			PoolID:   room.PoolID,
			Number:   room.Number,
			Floor:    room.Floor,
			Capacity: room.Capacity,
			Category: categoryOf(room),
		},
		Guest: models.PartnerAllocationGuestDTO{
			UserID: a.UserID,
			Name:   a.GuestName,
			Email:  a.GuestEmail,
			Phone:  a.GuestPhone,
			Gender: a.GuestGender,
		},
		RegistrationTransactionIDs: a.RegistrationTransactionIDs,
		PartnerRef:                 a.PartnerRef,
		Notes:                      a.Notes,
		CheckInAt:                  a.CheckInAt,
		CheckOutAt:                 a.CheckOutAt,
		ExpiresAt:                  a.ExpiresAt,
		ConfirmedAt:                a.ConfirmedAt,
		AllottedAt:                 a.AllottedAt,
		UpdatedAt:                  a.UpdatedAt,
	}
	if dto.RegistrationTransactionIDs == nil {
		dto.RegistrationTransactionIDs = []string{}
	}
	if pool != nil {
		dto.Room.PoolName = pool.Name
		dto.Room.PoolLocation = pool.Location
	}
	if a.PaymentTransactionID != nil {
		dto.Payment = &models.PartnerPaymentDTO{
			TransactionID: *a.PaymentTransactionID,
			Amount:        a.PaymentAmount,
			PaidAt:        a.PaidAt,
		}
	}
	if provisional != "" {
		dto.ProvisionalPassword = &provisional
	}
	return dto, nil
}

func internalErr(err error) error {
	return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
		SetCustAppError(custerr.SetErr(err))
}

func conflictErr(msg string, data map[string]any) error {
	e := custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_CONFLICT, custerr.ERR_KIND_CONFLICT).
		SetCustAppError(custerr.SetMessage(msg))
	if len(data) > 0 {
		e = e.SetCustAppError(custerr.SetData(data))
	}
	return e
}

func isExclusionViolation(err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}
	return pgErr.Code == "23505" || pgErr.Code == "23P01"
}

// peakOccupancy is the maximum number of live stays that occupy the room on
// any single night. Sequential [1–3) then [3–7) stays count as 1, not 2.
func peakOccupancy(allots []repo.Allotment) int {
	type ev struct {
		t time.Time
		d int
	}
	events := make([]ev, 0, len(allots)*2)
	for i := range allots {
		events = append(events, ev{allots[i].CheckInAt, 1}, ev{allots[i].CheckOutAt, -1})
	}
	sort.Slice(events, func(i, j int) bool {
		if events[i].t.Equal(events[j].t) {
			return events[i].d < events[j].d
		}
		return events[i].t.Before(events[j].t)
	})
	cur, peak := 0, 0
	for _, e := range events {
		cur += e.d
		if cur > peak {
			peak = cur
		}
	}
	return peak
}

func derivePoolStatus(capacity, allotted int) string {
	if capacity <= 0 {
		return models.PoolStatusReady
	}
	if allotted >= capacity {
		return models.PoolStatusFull
	}
	if float64(allotted)/float64(capacity) >= 0.7 {
		return models.PoolStatusFillingFast
	}
	return models.PoolStatusReady
}

func (s *impl) resolveGuestRequester(ctx context.Context, name, email string) (uuid.UUID, string, error) {
	return userprovision.EnsureVerifiedUser(ctx, s.store, name, email)
}

func normalizeRoomType(t string) string {
	return strings.ToUpper(strings.TrimSpace(t))
}

func nowUTC() time.Time { return time.Now().UTC() }

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
