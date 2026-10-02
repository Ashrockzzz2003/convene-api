package staffallotment

import (
	"context"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/staffallotment"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/staffallotment"
	"github.com/google/uuid"
)

func (s *impl) Update(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
	req *models.UpdateStaffAllotmentRequest,
) (models.StaffAllotmentDTO, error) {
	var out models.StaffAllotmentDTO
	existing, err := s.store.GetStaffAllotmentRepo().GetByID(ctx, id)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if existing == nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}

	canWrite := s.canAuthorize(principal, "staff.write", &existing.OrgID)
	if !canWrite {
		// Assignees may change workflow status on their own allotment only.
		if !isStatusOnlyPatch(req) {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
		}
		ok, err := s.isAssignee(ctx, principal.UserID, existing)
		if err != nil {
			return out, err
		}
		if !ok {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
		}
	}

	memberID := existing.OrgMemberID
	if req.UserID != nil {
		member, err := s.store.GetStaffAllotmentRepo().GetOrgMemberByOrgAndUser(ctx, existing.OrgID, *req.UserID)
		if err != nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if member == nil || member.State != "active" {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
				SetCustAppError(custerr.SetMessage("user is not an active member of the org"))
		}
		memberID = member.ID
	}

	venueID := existing.VenueID
	if req.VenueID != nil {
		venue, err := s.store.GetVenueRepo().GetVenueByID(ctx, *req.VenueID)
		if err != nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if venue == nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
		venueID = req.VenueID
	}

	title := existing.Title
	if req.Title != nil {
		title = *req.Title
	}
	description := existing.Description
	if req.Description != nil {
		description = req.Description
	}
	status := existing.Status
	if req.Status != nil {
		status = *req.Status
	}
	startAt := existing.StartAt
	if req.StartAt != nil {
		startAt = req.StartAt
	}
	endAt := existing.EndAt
	if req.EndAt != nil {
		endAt = req.EndAt
	}

	err = s.inTx(ctx, func(txs *impl) error {
		row, err := txs.store.GetStaffAllotmentRepo().Update(ctx, repo.UpdateParams{
			ID:          id,
			OrgMemberID: memberID,
			VenueID:     venueID,
			Title:       title,
			Description: description,
			Status:      status,
			FromStatus:  existing.Status,
			StartAt:     startAt,
			EndAt:       endAt,
			UpdatedAt:   time.Now().UTC(),
		})
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if row == nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
				SetCustAppError(custerr.SetMessage("status changed concurrently"))
		}
		out = mapDTO(row)
		return nil
	})
	return out, err
}

func isStatusOnlyPatch(req *models.UpdateStaffAllotmentRequest) bool {
	if req == nil || req.Status == nil {
		return false
	}
	return req.UserID == nil &&
		req.VenueID == nil &&
		req.Title == nil &&
		req.Description == nil &&
		req.StartAt == nil &&
		req.EndAt == nil
}

func (s *impl) isAssignee(
	ctx context.Context,
	userID uuid.UUID,
	existing *repo.StaffAllotment,
) (bool, error) {
	member, err := s.store.GetStaffAllotmentRepo().GetOrgMemberByOrgAndUser(ctx, existing.OrgID, userID)
	if err != nil {
		return false, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if member == nil || member.State != "active" {
		return false, nil
	}
	return member.ID == existing.OrgMemberID, nil
}
