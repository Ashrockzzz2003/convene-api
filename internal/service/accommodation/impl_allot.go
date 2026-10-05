package accommodation

import (
	"context"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/accommodation"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/accommodation"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/google/uuid"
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
	email := textutils.NormalizeEmail(req.GuestEmail)
	err = s.inTx(ctx, func(txs *impl) error {
		arepo := txs.store.GetAccommodationRepo()
		now := nowUTC()
		// Lapsed partner holds must be swept so they neither occupy a night
		// nor trip the one-live-booking-per-email unique index.
		if _, err := arepo.ExpireStaleAllotments(ctx, now); err != nil {
			return internalErr(err)
		}
		if _, err := arepo.GetRoomByIDForUpdate(ctx, roomID); err != nil {
			return internalErr(err)
		}
		stay := repo.StayWindow{CheckIn: req.CheckInAt.UTC(), CheckOut: req.CheckOutAt.UTC()}
		lives, err := arepo.ListActiveAllotmentsByGuestEmail(ctx, email, now)
		if err != nil {
			return internalErr(err)
		}
		if len(lives) > 0 {
			return conflictErr("guest already has an active allotment", map[string]any{
				"allocation_id": lives[0].ID,
				"status":        lives[0].Status,
			})
		}
		count, err := arepo.CountActiveAllotmentsByRoomID(ctx, roomID, now, stay)
		if err != nil {
			return internalErr(err)
		}
		if int(count) >= room.Capacity {
			return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
				SetCustAppError(custerr.SetMessage("room is at capacity"))
		}
		userID, provisional, err := txs.resolveGuestRequester(ctx, strings.TrimSpace(req.GuestName), email)
		if err != nil {
			return err
		}
		row, err := arepo.InsertAllotment(ctx, repo.InsertAllotmentParams{
			ID:                         idutils.NewUUID(),
			RoomID:                     roomID,
			UserID:                     userID,
			GuestName:                  strings.TrimSpace(req.GuestName),
			GuestEmail:                 email,
			Status:                     models.AllotmentStatusConfirmed,
			Source:                     models.AllotmentSourceStaff,
			RegistrationTransactionIDs: []string{},
			Notes:                      req.Notes,
			CheckInAt:                  req.CheckInAt.UTC(),
			CheckOutAt:                 req.CheckOutAt.UTC(),
			ConfirmedAt:                &now,
			AllottedAt:                 now,
		})
		if err != nil {
			if isExclusionViolation(err) {
				return conflictErr("guest already has an active allotment", nil)
			}
			return internalErr(err)
		}
		if err := arepo.CancelOpenRequestByUserID(ctx, userID, now); err != nil {
			return internalErr(err)
		}
		out = mapBed(row, provisional)
		return nil
	})
	return out, err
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
	if err := models.ValidateStayWindow(checkIn, checkOut); err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage(err.Error()))
	}
	err = s.inTx(ctx, func(txs *impl) error {
		row, err := txs.store.GetAccommodationRepo().UpdateAllotment(ctx, repo.UpdateAllotmentParams{
			ID:         allotID,
			Notes:      notes,
			CheckInAt:  checkIn,
			CheckOutAt: checkOut,
			UpdatedAt:  nowUTC(),
		})
		if err != nil {
			if isExclusionViolation(err) {
				return conflictErr("guest already has an active allotment", nil)
			}
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		out = mapBed(row, "")
		return nil
	})
	return out, err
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
	return s.inTx(ctx, func(txs *impl) error {
		if err := txs.store.GetAccommodationRepo().DeleteAllotment(ctx, allotID); err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		return nil
	})
}
