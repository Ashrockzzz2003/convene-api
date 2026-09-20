package accommodation

import (
	"context"
	"errors"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/accommodation"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/accommodation"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *impl) CreateBedAllotment(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	poolID, roomID uuid.UUID,
	req *models.CreateBedAllotmentRequest,
) (models.BedAllotmentDTO, error) {
	var out models.BedAllotmentDTO
	pool, err := s.requirePool(ctx, poolID)
	if err != nil {
		return out, err
	}
	if err := s.authorize(principal, "accommodation.allot", &pool.OrgID); err != nil {
		return out, err
	}
	room, err := s.requireRoomInPool(ctx, poolID, roomID)
	if err != nil {
		return out, err
	}
	count, err := s.store.GetAccommodationRepo().CountAllotmentsByRoomID(ctx, roomID)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if int(count) >= room.Capacity {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("room is at capacity"))
	}
	email := textutils.NormalizeEmail(req.GuestEmail)
	userID, provisional, err := s.resolveGuestRequester(ctx, strings.TrimSpace(req.GuestName), email)
	if err != nil {
		return out, err
	}
	row, err := s.store.GetAccommodationRepo().InsertAllotment(ctx, repo.InsertAllotmentParams{
		ID:         idutils.NewUUID(),
		RoomID:     roomID,
		UserID:     userID,
		GuestName:  strings.TrimSpace(req.GuestName),
		GuestEmail: email,
		Notes:      req.Notes,
		CheckInAt:  req.CheckInAt.UTC(),
		CheckOutAt: req.CheckOutAt.UTC(),
		AllottedAt: nowUTC(),
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
				SetCustAppError(custerr.SetMessage("guest already allotted to this room"))
		}
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	_ = s.store.GetAccommodationRepo().CancelOpenRequestByUserID(ctx, userID, nowUTC())
	return mapBed(row, provisional), nil
}

func (s *impl) UpdateBedAllotment(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	poolID, roomID, allotID uuid.UUID,
	req *models.UpdateBedAllotmentRequest,
) (models.BedAllotmentDTO, error) {
	var out models.BedAllotmentDTO
	pool, err := s.requirePool(ctx, poolID)
	if err != nil {
		return out, err
	}
	if err := s.authorize(principal, "accommodation.allot", &pool.OrgID); err != nil {
		return out, err
	}
	if _, err := s.requireRoomInPool(ctx, poolID, roomID); err != nil {
		return out, err
	}
	existing, err := s.store.GetAccommodationRepo().GetAllotmentByID(ctx, allotID)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if existing == nil || existing.RoomID != roomID {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	checkIn := existing.CheckInAt
	checkOut := existing.CheckOutAt
	notes := existing.Notes
	if req.CheckInAt != nil {
		checkIn = req.CheckInAt.UTC()
	}
	if req.CheckOutAt != nil {
		checkOut = req.CheckOutAt.UTC()
	}
	if req.Notes != nil {
		notes = req.Notes
	}
	if !checkOut.After(checkIn) {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("check_out_at must be after check_in_at"))
	}
	row, err := s.store.GetAccommodationRepo().UpdateAllotment(ctx, repo.UpdateAllotmentParams{
		ID:         allotID,
		Notes:      notes,
		CheckInAt:  checkIn,
		CheckOutAt: checkOut,
	})
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	return mapBed(row, ""), nil
}

func (s *impl) DeleteBedAllotment(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	poolID, roomID, allotID uuid.UUID,
) error {
	pool, err := s.requirePool(ctx, poolID)
	if err != nil {
		return err
	}
	if err := s.authorize(principal, "accommodation.allot", &pool.OrgID); err != nil {
		return err
	}
	if _, err := s.requireRoomInPool(ctx, poolID, roomID); err != nil {
		return err
	}
	existing, err := s.store.GetAccommodationRepo().GetAllotmentByID(ctx, allotID)
	if err != nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if existing == nil || existing.RoomID != roomID {
		return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	if err := s.store.GetAccommodationRepo().DeleteAllotment(ctx, allotID); err != nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	return nil
}
