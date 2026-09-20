package accommodation

import (
	"context"
	"strings"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/accommodation"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/accommodation"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/userprovision"
	"github.com/google/uuid"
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
		allotted += len(dto.Allotments)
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
	allots, err := s.store.GetAccommodationRepo().ListAllotmentsByRoomID(ctx, room.ID)
	if err != nil {
		return models.RoomDTO{}, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	beds := make([]models.BedAllotmentDTO, 0, len(allots))
	for i := range allots {
		beds = append(beds, mapBed(&allots[i], ""))
	}
	dto := models.RoomDTO{
		ID:            room.ID,
		PoolID:        room.PoolID,
		Number:        room.Number,
		Floor:         room.Floor,
		RoomType:      room.RoomType,
		Capacity:      room.Capacity,
		Notes:         room.Notes,
		AvailableBeds: max(0, room.Capacity-len(allots)),
		Allotments:    beds,
		CreatedAt:     room.CreatedAt,
		UpdatedAt:     room.UpdatedAt,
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
		ID:         a.ID,
		RoomID:     a.RoomID,
		UserID:     a.UserID,
		GuestName:  a.GuestName,
		GuestEmail: a.GuestEmail,
		Notes:      a.Notes,
		CheckInAt:  a.CheckInAt,
		CheckOutAt: a.CheckOutAt,
		AllottedAt: a.AllottedAt,
	}
	if provisional != "" {
		dto.ProvisionalPassword = &provisional
	}
	return dto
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
