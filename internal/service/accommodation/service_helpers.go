package accommodation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/accommodation"
	statusrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/statusupdate"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/accommodation"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/userprovision"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	targetTypePool      = "accommodation_pool"
	targetTypeRoom      = "accommodation_room"
	targetTypeAllotment = "accommodation_allotment"
)

type allotmentAmendmentMeta struct {
	Type           string    `json:"type"`
	Reason         *string   `json:"reason,omitempty"`
	FromRoomID     uuid.UUID `json:"from_room_id"`
	FromRoomNumber string    `json:"from_room_number"`
	ToRoomID       uuid.UUID `json:"to_room_id"`
	ToRoomNumber   string    `json:"to_room_number"`
	FromCheckInAt  time.Time `json:"from_check_in_at"`
	ToCheckInAt    time.Time `json:"to_check_in_at"`
	FromCheckOutAt time.Time `json:"from_check_out_at"`
	ToCheckOutAt   time.Time `json:"to_check_out_at"`
	TransactionID  *string   `json:"transaction_id,omitempty"`
	Amount         *float64  `json:"amount,omitempty"`
	ActorType      string    `json:"actor_type,omitempty"`
}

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
	amendments, err := s.loadAmendmentsByOrg(ctx, pool.OrgID)
	if err != nil {
		return models.PoolDTO{}, err
	}
	return s.enrichPoolWithAmendments(ctx, pool, amendments)
}

func (s *impl) enrichPoolWithAmendments(
	ctx context.Context,
	pool *repo.Pool,
	amendments map[uuid.UUID][]models.AllotmentAmendmentDTO,
) (models.PoolDTO, error) {
	rooms, err := s.store.GetAccommodationRepo().ListRoomsByPoolID(ctx, pool.ID)
	if err != nil {
		return models.PoolDTO{}, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	roomDTOs := make([]models.RoomDTO, 0, len(rooms))
	capacity := 0
	allotted := 0
	for i := range rooms {
		dto, err := s.enrichRoomWithAmendments(ctx, &rooms[i], false, amendments)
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
	return s.enrichRoomWithAmendments(ctx, room, withStaff, nil)
}

func (s *impl) enrichRoomWithAmendments(
	ctx context.Context,
	room *repo.Room,
	withStaff bool,
	amendments map[uuid.UUID][]models.AllotmentAmendmentDTO,
) (models.RoomDTO, error) {
	allots, err := s.store.GetAccommodationRepo().ListActiveAllotmentsByRoomID(ctx, room.ID, nowUTC())
	if err != nil {
		return models.RoomDTO{}, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	beds := make([]models.BedAllotmentDTO, 0, len(allots))
	for i := range allots {
		bed := mapBed(&allots[i], "")
		var history []models.AllotmentAmendmentDTO
		if amendments != nil {
			history = amendments[allots[i].ID]
		} else {
			history, err = s.loadAmendmentsForAllotment(ctx, allots[i].ID)
			if err != nil {
				return models.RoomDTO{}, err
			}
		}
		attachAmendments(&bed, history)
		beds = append(beds, bed)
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
	history, err := s.loadAmendmentsForAllotment(ctx, a.ID)
	if err != nil {
		return models.PartnerAllocationDTO{}, err
	}
	if len(history) > 0 {
		latest := history[0]
		dto.LatestAmendment = &latest
		dto.Amendments = history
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

// checkRoomFitsWindow checks whether adding [checkIn, checkOut) to a room's
// active allotments (ignoring excludeID, if non-nil) keeps peak occupancy
// within capacity across [checkIn, checkOut). When it does not fit, clashes
// lists the overlapping stays ordered by check-in time.
func checkRoomFitsWindow(
	allots []repo.Allotment,
	capacity int,
	excludeID uuid.UUID,
	checkIn, checkOut time.Time,
) (bool, []repo.Allotment) {
	clashes := make([]repo.Allotment, 0, len(allots))
	windowed := make([]repo.Allotment, 0, len(allots)+1)
	for i := range allots {
		if excludeID != uuid.Nil && allots[i].ID == excludeID {
			continue
		}
		if !models.StaysOverlap(allots[i].CheckInAt, allots[i].CheckOutAt, checkIn, checkOut) {
			continue
		}
		clashes = append(clashes, allots[i])
		in := allots[i].CheckInAt
		if in.Before(checkIn) {
			in = checkIn
		}
		out := allots[i].CheckOutAt
		if out.After(checkOut) {
			out = checkOut
		}
		windowed = append(windowed, repo.Allotment{CheckInAt: in, CheckOutAt: out})
	}
	windowed = append(windowed, repo.Allotment{CheckInAt: checkIn, CheckOutAt: checkOut})
	if peakOccupancy(windowed) <= capacity {
		return true, nil
	}
	sort.Slice(clashes, func(i, j int) bool {
		if clashes[i].CheckInAt.Equal(clashes[j].CheckInAt) {
			return clashes[i].ID.String() < clashes[j].ID.String()
		}
		return clashes[i].CheckInAt.Before(clashes[j].CheckInAt)
	})
	return false, clashes
}

func attachAmendments(bed *models.BedAllotmentDTO, history []models.AllotmentAmendmentDTO) {
	if len(history) == 0 {
		return
	}
	latest := history[0]
	bed.LatestAmendment = &latest
	bed.Amendments = history
}

func (s *impl) lookupUserDisplay(ctx context.Context, cache map[uuid.UUID][2]string, userID uuid.UUID) (string, string) {
	if userID == uuid.Nil {
		return "", ""
	}
	if v, ok := cache[userID]; ok {
		return v[0], v[1]
	}
	u, err := s.store.GetStaffRepo().GetUserByID(ctx, userID)
	if err != nil || u == nil {
		cache[userID] = [2]string{}
		return "", ""
	}
	cache[userID] = [2]string{u.Name, u.EmailNormalized}
	return u.Name, u.EmailNormalized
}

func (s *impl) mapAmendmentRow(
	ctx context.Context,
	cache map[uuid.UUID][2]string,
	row *statusrepo.StatusUpdate,
) models.AllotmentAmendmentDTO {
	var meta allotmentAmendmentMeta
	if len(row.Meta) > 0 {
		_ = json.Unmarshal(row.Meta, &meta)
	}
	amendType := meta.Type
	if amendType == "" && row.Title != nil {
		amendType = *row.Title
	}
	if amendType == "" {
		amendType = models.AmendmentTypeUpdated
	}
	actorType := meta.ActorType
	if actorType == "" {
		if row.Source == models.AllotmentSourcePartner {
			actorType = models.AmendmentActorPartner
		} else {
			actorType = models.AmendmentActorStaff
		}
	}
	var actorUserID *uuid.UUID
	var name, email string
	if actorType == models.AmendmentActorPartner {
		name = "Partner API"
	} else {
		uid := row.AuthorUserID
		actorUserID = &uid
		name, email = s.lookupUserDisplay(ctx, cache, row.AuthorUserID)
	}
	return models.AllotmentAmendmentDTO{
		ID:             row.ID,
		Type:           amendType,
		Reason:         meta.Reason,
		Message:        row.Message,
		FromRoomID:     meta.FromRoomID,
		FromRoomNumber: meta.FromRoomNumber,
		ToRoomID:       meta.ToRoomID,
		ToRoomNumber:   meta.ToRoomNumber,
		FromCheckInAt:  meta.FromCheckInAt,
		ToCheckInAt:    meta.ToCheckInAt,
		FromCheckOutAt: meta.FromCheckOutAt,
		ToCheckOutAt:   meta.ToCheckOutAt,
		TransactionID:  meta.TransactionID,
		Amount:         meta.Amount,
		ActorType:      actorType,
		ActorUserID:    actorUserID,
		ActorName:      name,
		ActorEmail:     email,
		CreatedAt:      row.CreatedAt,
	}
}

func (s *impl) loadAmendmentsByOrg(ctx context.Context, orgID uuid.UUID) (map[uuid.UUID][]models.AllotmentAmendmentDTO, error) {
	rows, err := s.store.GetStatusUpdateRepo().ListByOrgID(ctx, orgID)
	if err != nil {
		return nil, internalErr(err)
	}
	out := make(map[uuid.UUID][]models.AllotmentAmendmentDTO)
	cache := make(map[uuid.UUID][2]string)
	for i := range rows {
		if rows[i].TargetType != targetTypeAllotment {
			continue
		}
		dto := s.mapAmendmentRow(ctx, cache, &rows[i])
		out[rows[i].TargetID] = append(out[rows[i].TargetID], dto)
	}
	return out, nil
}

func (s *impl) loadAmendmentsForAllotment(ctx context.Context, allotID uuid.UUID) ([]models.AllotmentAmendmentDTO, error) {
	rows, err := s.store.GetStatusUpdateRepo().ListByTarget(ctx, targetTypeAllotment, allotID)
	if err != nil {
		return nil, internalErr(err)
	}
	if len(rows) == 0 {
		return nil, nil
	}
	cache := make(map[uuid.UUID][2]string)
	out := make([]models.AllotmentAmendmentDTO, 0, len(rows))
	for i := range rows {
		out = append(out, s.mapAmendmentRow(ctx, cache, &rows[i]))
	}
	return out, nil
}

func isRoomUpgrade(src, dst *repo.Room) bool {
	if src == nil || dst == nil || src.ID == dst.ID {
		return false
	}
	if !src.AC && dst.AC {
		return true
	}
	if !src.AttachedBathroom && dst.AttachedBathroom {
		return true
	}
	if src.Capacity > 1 && dst.Capacity == 1 {
		return true
	}
	return false
}

func inferAmendmentType(srcRoom, dstRoom *repo.Room, fromIn, fromOut, toIn, toOut time.Time) string {
	extended := toOut.After(fromOut) || toIn.Before(fromIn)
	shortened := !extended && (toOut.Before(fromOut) || toIn.After(fromIn))
	moved := srcRoom != nil && dstRoom != nil && srcRoom.ID != dstRoom.ID
	upgraded := isRoomUpgrade(srcRoom, dstRoom)
	switch {
	case extended && upgraded:
		return models.AmendmentTypeExtendedAndUpgraded
	case upgraded:
		return models.AmendmentTypeUpgraded
	case extended:
		return models.AmendmentTypeExtended
	case moved:
		return models.AmendmentTypeMoved
	case shortened:
		return models.AmendmentTypeShortened
	default:
		return models.AmendmentTypeUpdated
	}
}

func formatAmendmentMessage(
	amendType string,
	fromRoomNumber, toRoomNumber string,
	fromIn, fromOut, toIn, toOut time.Time,
	reason *string,
) string {
	parts := make([]string, 0, 3)
	if fromRoomNumber != toRoomNumber {
		parts = append(parts, fmt.Sprintf("Room %s -> %s", fromRoomNumber, toRoomNumber))
	}
	if !fromIn.Equal(toIn) || !fromOut.Equal(toOut) {
		parts = append(parts, fmt.Sprintf("Stay %s..%s -> %s..%s",
			fromIn.UTC().Format("2006-01-02"),
			fromOut.UTC().Format("2006-01-02"),
			toIn.UTC().Format("2006-01-02"),
			toOut.UTC().Format("2006-01-02"),
		))
	}
	if len(parts) == 0 {
		parts = append(parts, fmt.Sprintf("%s on Room %s", amendType, toRoomNumber))
	}
	msg := strings.Join(parts, "; ")
	if reason != nil && strings.TrimSpace(*reason) != "" {
		msg += " (" + strings.TrimSpace(*reason) + ")"
	}
	return msg
}

func clashingAllotmentSummaries(clashes []repo.Allotment) []map[string]any {
	out := make([]map[string]any, 0, len(clashes))
	for i := range clashes {
		out = append(out, map[string]any{
			"id":           clashes[i].ID,
			"guest_name":   clashes[i].GuestName,
			"guest_email":  clashes[i].GuestEmail,
			"check_in_at":  clashes[i].CheckInAt,
			"check_out_at": clashes[i].CheckOutAt,
		})
	}
	return out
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
