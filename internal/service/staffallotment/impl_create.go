package staffallotment

import (
	"context"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/staffallotment"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/staffallotment"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/google/uuid"
)

func (s *impl) Create(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	req *models.CreateStaffAllotmentRequest,
) (models.StaffAllotmentDTO, error) {
	var out models.StaffAllotmentDTO
	orgID := req.OrgID
	if err := s.authorize(principal, "staff.write", &orgID); err != nil {
		return out, err
	}

	venueID, err := s.resolveVenueID(ctx, req.TargetType, req.TargetID, req.VenueID)
	if err != nil {
		return out, err
	}

	member, err := s.store.GetStaffAllotmentRepo().GetOrgMemberByOrgAndUser(ctx, orgID, req.UserID)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if member == nil || member.State != "active" {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("user is not an active member of the org"))
	}

	status := "upcoming"
	if req.Status != nil && *req.Status != "" {
		status = *req.Status
	}

	err = s.inTx(ctx, func(txs *impl) error {
		row, err := txs.store.GetStaffAllotmentRepo().Insert(ctx, repo.InsertParams{
			ID:          idutils.NewUUID(),
			OrgID:       orgID,
			OrgMemberID: member.ID,
			TargetType:  req.TargetType,
			TargetID:    req.TargetID,
			VenueID:     venueID,
			Title:       req.Title,
			Description: req.Description,
			Status:      status,
			StartAt:     req.StartAt,
			EndAt:       req.EndAt,
			CreatedAt:   time.Now().UTC(),
		})
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		out = mapDTO(row)
		return nil
	})
	return out, err
}

func (s *impl) resolveVenueID(
	ctx context.Context,
	targetType string,
	targetID uuid.UUID,
	venueID *uuid.UUID,
) (*uuid.UUID, error) {
	if targetType == models.TargetTypeVenue {
		venue, err := s.store.GetVenueRepo().GetVenueByID(ctx, targetID)
		if err != nil {
			return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if venue == nil {
			return nil, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
		if venueID != nil && *venueID != targetID {
			return nil, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
				SetCustAppError(custerr.SetMessage("venue_id must match target_id for target_type=venue"))
		}
		id := targetID
		return &id, nil
	}
	if targetType == models.TargetTypeTransportRequest {
		req, err := s.store.GetTransportRepo().GetRequestByID(ctx, targetID)
		if err != nil {
			return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if req == nil {
			return nil, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
	}
	if targetType == models.TargetTypeAccommodationPool {
		pool, err := s.store.GetAccommodationRepo().GetPoolByID(ctx, targetID)
		if err != nil {
			return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if pool == nil {
			return nil, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
	}
	if targetType == models.TargetTypeAccommodationRoom {
		room, err := s.store.GetAccommodationRepo().GetRoomByID(ctx, targetID)
		if err != nil {
			return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if room == nil {
			return nil, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
	}
	if targetType == models.TargetTypeEvent {
		ev, err := s.store.GetEventRepo().GetEventByID(ctx, targetID)
		if err != nil {
			return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if ev == nil {
			return nil, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
		if venueID == nil {
			id := ev.VenueID
			return &id, nil
		}
	}
	if targetType == models.TargetTypePoster {
		poster, err := s.store.GetPosterRepo().GetHeadByLineageID(ctx, targetID)
		if err != nil {
			return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if poster == nil {
			return nil, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
		if venueID == nil && poster.VenueID != nil {
			id := *poster.VenueID
			return &id, nil
		}
	}
	if venueID != nil {
		venue, err := s.store.GetVenueRepo().GetVenueByID(ctx, *venueID)
		if err != nil {
			return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if venue == nil {
			return nil, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
	}
	return venueID, nil
}
