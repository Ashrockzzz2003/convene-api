package accommodation

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/accommodation"
	statusrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/statusupdate"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/accommodation"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	statusmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/statusupdate"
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
	if _, err := s.requireRoomInPool(ctx, poolID, roomID); err != nil {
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
		lockedRoom, err := arepo.GetRoomByIDForUpdate(ctx, roomID)
		if err != nil {
			return internalErr(err)
		}
		if lockedRoom == nil || lockedRoom.PoolID != poolID {
			return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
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
		roomAllots, err := arepo.ListActiveAllotmentsByRoomID(ctx, roomID, now)
		if err != nil {
			return internalErr(err)
		}
		if ok, clashes := checkRoomFitsWindow(roomAllots, lockedRoom.Capacity, uuid.Nil, stay.CheckIn, stay.CheckOut); !ok {
			return conflictErr("room is at capacity for the requested dates", map[string]any{
				"room_id":             roomID,
				"capacity":            lockedRoom.Capacity,
				"clashing_allotments": clashingAllotmentSummaries(clashes),
			})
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
	targetRoomID := roomID
	if req.RoomID != nil && *req.RoomID != roomID {
		targetRoomID = *req.RoomID
		destRoom, err := s.store.GetAccommodationRepo().GetRoomByID(ctx, targetRoomID)
		if err != nil {
			return out, internalErr(err)
		}
		if destRoom == nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
		destPool, err := s.requirePool(ctx, destRoom.PoolID)
		if err != nil {
			return out, err
		}
		if destPool.OrgID != pool.OrgID {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
	}
	err = s.inTx(ctx, func(txs *impl) error {
		arepo := txs.store.GetAccommodationRepo()
		now := nowUTC()
		if _, err := arepo.ExpireStaleAllotments(ctx, now); err != nil {
			return internalErr(err)
		}

		// Lock involved room rows in deterministic UUID order to avoid AB-BA deadlocks.
		lockIDs := []uuid.UUID{roomID}
		if targetRoomID != roomID {
			if targetRoomID.String() < roomID.String() {
				lockIDs = []uuid.UUID{targetRoomID, roomID}
			} else {
				lockIDs = []uuid.UUID{roomID, targetRoomID}
			}
		}
		var lockedSrc, lockedTarget *repo.Room
		for _, id := range lockIDs {
			r, err := arepo.GetRoomByIDForUpdate(ctx, id)
			if err != nil {
				return internalErr(err)
			}
			if r == nil {
				return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
			}
			if id == roomID {
				lockedSrc = r
			}
			if id == targetRoomID {
				lockedTarget = r
			}
		}
		if lockedSrc == nil || lockedSrc.PoolID != poolID || lockedTarget == nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
		if targetRoomID != roomID {
			destPool, err := arepo.GetPoolByID(ctx, lockedTarget.PoolID)
			if err != nil {
				return internalErr(err)
			}
			if destPool == nil || destPool.OrgID != pool.OrgID {
				return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
			}
		}

		existing, err := arepo.GetAllotmentByIDForUpdate(ctx, allotID)
		if err != nil {
			return internalErr(err)
		}
		if existing == nil || existing.RoomID != roomID {
			return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
		if effectiveStatus(existing, now) == models.AllotmentStatusExpired {
			return conflictErr("allotment has expired", map[string]any{
				"allocation_id": existing.ID,
				"status":        models.AllotmentStatusExpired,
			})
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
			return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
				SetCustAppError(custerr.SetMessage(err.Error()))
		}

		roomAllots, err := arepo.ListActiveAllotmentsByRoomID(ctx, lockedTarget.ID, now)
		if err != nil {
			return internalErr(err)
		}
		if ok, clashes := checkRoomFitsWindow(roomAllots, lockedTarget.Capacity, allotID, checkIn, checkOut); !ok {
			return conflictErr("room is at capacity for the requested dates", map[string]any{
				"room_id":             lockedTarget.ID,
				"capacity":            lockedTarget.Capacity,
				"clashing_allotments": clashingAllotmentSummaries(clashes),
			})
		}

		row, err := arepo.UpdateAllotment(ctx, repo.UpdateAllotmentParams{
			ID:         allotID,
			RoomID:     lockedTarget.ID,
			Notes:      notes,
			CheckInAt:  checkIn,
			CheckOutAt: checkOut,
			UpdatedAt:  now,
		})
		if err != nil {
			if isExclusionViolation(err) {
				return conflictErr("guest already has an active allotment", nil)
			}
			return internalErr(err)
		}

		amendType := inferAmendmentType(lockedSrc, lockedTarget, existing.CheckInAt, existing.CheckOutAt, checkIn, checkOut)
		if req.AmendmentType != nil && strings.TrimSpace(*req.AmendmentType) != "" {
			normalized, err := models.NormalizeAmendmentType(*req.AmendmentType)
			if err != nil {
				return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
					SetCustAppError(custerr.SetMessage(err.Error()))
			}
			amendType = normalized
		}
		var reason *string
		if req.AmendmentReason != nil && strings.TrimSpace(*req.AmendmentReason) != "" {
			trimmed := strings.TrimSpace(*req.AmendmentReason)
			reason = &trimmed
		}
		if principal.UserID != uuid.Nil {
			metaBytes, err := json.Marshal(allotmentAmendmentMeta{
				Type:           amendType,
				Reason:         reason,
				FromRoomID:     lockedSrc.ID,
				FromRoomNumber: lockedSrc.Number,
				ToRoomID:       lockedTarget.ID,
				ToRoomNumber:   lockedTarget.Number,
				FromCheckInAt:  existing.CheckInAt,
				ToCheckInAt:    checkIn,
				FromCheckOutAt: existing.CheckOutAt,
				ToCheckOutAt:   checkOut,
				ActorType:      models.AmendmentActorStaff,
			})
			if err != nil {
				return internalErr(err)
			}
			title := amendType
			msg := formatAmendmentMessage(
				amendType,
				lockedSrc.Number,
				lockedTarget.Number,
				existing.CheckInAt,
				existing.CheckOutAt,
				checkIn,
				checkOut,
				reason,
			)
			if _, err := txs.store.GetStatusUpdateRepo().Insert(ctx, statusrepo.InsertParams{
				ID:           idutils.NewUUID(),
				OrgID:        pool.OrgID,
				TargetType:   targetTypeAllotment,
				TargetID:     allotID,
				Title:        &title,
				Message:      msg,
				Category:     statusmodels.CategoryAccommodation,
				Severity:     statusmodels.SeverityLow,
				Source:       statusmodels.SourceManual,
				AuthorUserID: principal.UserID,
				Meta:         metaBytes,
				CreatedAt:    now,
			}); err != nil {
				return internalErr(err)
			}
		}

		out = mapBed(row, "")
		history, err := txs.loadAmendmentsForAllotment(ctx, allotID)
		if err != nil {
			return err
		}
		attachAmendments(&out, history)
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
