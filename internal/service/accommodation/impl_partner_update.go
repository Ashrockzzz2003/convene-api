package accommodation

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/accommodation"
	statusrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/statusupdate"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/accommodation"
	statusmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/statusupdate"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/google/uuid"
)

// PartnerUpdateAllocation amends a partner allocation in place for /extend-stay
// and /upgrade-stay flows. It keeps the guest in their current room whenever
// the requested category is unchanged and the room fits the new window;
// otherwise it atomically moves the allocation to an available room matching
// the requested category while preserving partner/payment metadata and
// recording an audit entry attributed to the Partner API.
func (s *impl) PartnerUpdateAllocation(
	ctx context.Context,
	allotID uuid.UUID,
	req *models.PartnerUpdateAllocationRequest,
) (models.PartnerAllocationDTO, error) {
	var out models.PartnerAllocationDTO
	orgID, err := s.accommodationOrgID(ctx)
	if err != nil {
		return out, err
	}
	txnID := trimPtr(req.TransactionID)

	err = s.inTx(ctx, func(txs *impl) error {
		arepo := txs.store.GetAccommodationRepo()
		now := nowUTC()
		if _, err := arepo.ExpireStaleAllotments(ctx, now); err != nil {
			return internalErr(err)
		}

		existing, err := arepo.GetAllotmentByIDForUpdate(ctx, allotID)
		if err != nil {
			return internalErr(err)
		}
		if existing == nil || existing.Source != models.AllotmentSourcePartner {
			return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
		if effectiveStatus(existing, now) == models.AllotmentStatusExpired {
			return conflictErr("hold expired; the bed has been released", map[string]any{
				"allocation_id": existing.ID,
				"status":        models.AllotmentStatusExpired,
				"expired_at":    existing.ExpiresAt,
			})
		}

		if txnID != nil {
			prev, err := txs.loadAmendmentsForAllotment(ctx, allotID)
			if err != nil {
				return err
			}
			for i := range prev {
				if prev[i].TransactionID != nil && *prev[i].TransactionID == *txnID {
					out, err = txs.partnerAllocationDTO(ctx, existing, "", now)
					return err
				}
			}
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

		srcRoom, err := arepo.GetRoomByID(ctx, existing.RoomID)
		if err != nil {
			return internalErr(err)
		}
		if srcRoom == nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
		srcCat := categoryOf(srcRoom)
		targetCat := srcCat
		if req.Preferences != nil {
			targetCat = models.RoomCategory{
				Gender:           srcCat.Gender,
				Sharing:          *req.Preferences.Sharing,
				AC:               *req.Preferences.AC,
				AttachedBathroom: *req.Preferences.AttachedBathroom,
			}
		}

		var targetRoom *repo.Room
		var srcClashes []repo.Allotment

		// When the category is unchanged, prefer staying in the same room if it
		// fits the new stay window so guests are not moved unnecessarily.
		if targetCat == srcCat {
			srcAllots, err := arepo.ListActiveAllotmentsByRoomID(ctx, srcRoom.ID, now)
			if err != nil {
				return internalErr(err)
			}
			if fits, clashes := checkRoomFitsWindow(srcAllots, srcRoom.Capacity, allotID, checkIn, checkOut); fits {
				lockedSrc, err := arepo.GetRoomByIDForUpdate(ctx, srcRoom.ID)
				if err != nil {
					return internalErr(err)
				}
				if lockedSrc != nil {
					recheckAllots, err := arepo.ListActiveAllotmentsByRoomID(ctx, lockedSrc.ID, now)
					if err != nil {
						return internalErr(err)
					}
					if ok, c := checkRoomFitsWindow(recheckAllots, lockedSrc.Capacity, allotID, checkIn, checkOut); ok {
						targetRoom = lockedSrc
					} else {
						srcClashes = c
					}
				}
			} else {
				srcClashes = clashes
			}
		}

		if targetRoom == nil {
			stay := repo.StayWindow{CheckIn: checkIn, CheckOut: checkOut}
			candidates, err := arepo.ListRoomsWithOccupancy(ctx, orgID, repo.RoomFilter{
				Gender:           &targetCat.Gender,
				AC:               &targetCat.AC,
				AttachedBathroom: &targetCat.AttachedBathroom,
				Sharing:          &targetCat.Sharing,
			}, now, stay)
			if err != nil {
				return internalErr(err)
			}
			for i := range candidates {
				candID := candidates[i].ID
				if candID == srcRoom.ID {
					continue
				}
				candAllots, err := arepo.ListActiveAllotmentsByRoomID(ctx, candID, now)
				if err != nil {
					return internalErr(err)
				}
				if ok, _ := checkRoomFitsWindow(candAllots, candidates[i].Capacity, allotID, checkIn, checkOut); !ok {
					continue
				}
				lockedCand, err := arepo.GetRoomByIDForUpdate(ctx, candID)
				if err != nil {
					return internalErr(err)
				}
				if lockedCand == nil {
					continue
				}
				recheckAllots, err := arepo.ListActiveAllotmentsByRoomID(ctx, lockedCand.ID, now)
				if err != nil {
					return internalErr(err)
				}
				if ok, _ := checkRoomFitsWindow(recheckAllots, lockedCand.Capacity, allotID, checkIn, checkOut); ok {
					targetRoom = lockedCand
					break
				}
			}
		}

		if targetRoom == nil {
			data := map[string]any{
				"category": targetCat,
			}
			if len(srcClashes) > 0 {
				data["clashing_allotments"] = clashingAllotmentSummaries(srcClashes)
			}
			return conflictErr("no beds available for the requested dates and category", data)
		}

		row, err := arepo.UpdateAllotment(ctx, repo.UpdateAllotmentParams{
			ID:         allotID,
			RoomID:     targetRoom.ID,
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

		amendType := inferAmendmentType(srcRoom, targetRoom, existing.CheckInAt, existing.CheckOutAt, checkIn, checkOut)
		if req.AmendmentType != nil && strings.TrimSpace(*req.AmendmentType) != "" {
			normalized, err := models.NormalizeAmendmentType(*req.AmendmentType)
			if err != nil {
				return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
					SetCustAppError(custerr.SetMessage(err.Error()))
			}
			amendType = normalized
		}
		reason := trimPtr(req.AmendmentReason)
		metaBytes, err := json.Marshal(allotmentAmendmentMeta{
			Type:           amendType,
			Reason:         reason,
			FromRoomID:     srcRoom.ID,
			FromRoomNumber: srcRoom.Number,
			ToRoomID:       targetRoom.ID,
			ToRoomNumber:   targetRoom.Number,
			FromCheckInAt:  existing.CheckInAt,
			ToCheckInAt:    checkIn,
			FromCheckOutAt: existing.CheckOutAt,
			ToCheckOutAt:   checkOut,
			TransactionID:  txnID,
			Amount:         req.Amount,
			ActorType:      models.AmendmentActorPartner,
		})
		if err != nil {
			return internalErr(err)
		}
		title := amendType
		msg := formatAmendmentMessage(
			amendType,
			srcRoom.Number,
			targetRoom.Number,
			existing.CheckInAt,
			existing.CheckOutAt,
			checkIn,
			checkOut,
			reason,
		)
		if _, err := txs.store.GetStatusUpdateRepo().Insert(ctx, statusrepo.InsertParams{
			ID:           idutils.NewUUID(),
			OrgID:        orgID,
			TargetType:   targetTypeAllotment,
			TargetID:     allotID,
			Title:        &title,
			Message:      msg,
			Category:     statusmodels.CategoryAccommodation,
			Severity:     statusmodels.SeverityLow,
			Source:       models.AllotmentSourcePartner,
			AuthorUserID: existing.UserID,
			Meta:         metaBytes,
			CreatedAt:    now,
		}); err != nil {
			return internalErr(err)
		}

		out, err = txs.partnerAllocationDTO(ctx, row, "", now)
		return err
	})
	return out, err
}
