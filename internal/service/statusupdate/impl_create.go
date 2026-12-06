package statusupdate

import (
	"context"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/statusupdate"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/statusupdate"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
)

func (s *impl) Create(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	req *models.CreateStatusUpdateRequest,
) (models.StatusUpdateDTO, error) {
	var out models.StatusUpdateDTO
	orgID := req.OrgID
	if err := s.authorize(principal, "status.write", &orgID); err != nil {
		return out, err
	}

	if req.TargetType == models.TargetTypeVenue {
		venue, err := s.store.GetVenueRepo().GetVenueByID(ctx, req.TargetID)
		if err != nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if venue == nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
	}
	if req.TargetType == models.TargetTypeTransportRequest {
		tr, err := s.store.GetTransportRepo().GetRequestByID(ctx, req.TargetID)
		if err != nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if tr == nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
	}
	if req.TargetType == models.TargetTypeAccommodationPool {
		pool, err := s.store.GetAccommodationRepo().GetPoolByID(ctx, req.TargetID)
		if err != nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if pool == nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
	}
	if req.TargetType == models.TargetTypeAccommodationRoom {
		room, err := s.store.GetAccommodationRepo().GetRoomByID(ctx, req.TargetID)
		if err != nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if room == nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
	}
	if req.TargetType == models.TargetTypeEvent {
		ev, err := s.store.GetEventRepo().GetEventByID(ctx, req.TargetID)
		if err != nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if ev == nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
	}
	if req.TargetType == models.TargetTypePoster {
		poster, err := s.store.GetPosterRepo().GetHeadByLineageID(ctx, req.TargetID)
		if err != nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if poster == nil {
			return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
	}

	now := time.Now().UTC()
	var row *repo.StatusUpdate
	err := s.inTx(ctx, func(txs *impl) error {
		inserted, err := txs.store.GetStatusUpdateRepo().Insert(ctx, repo.InsertParams{
			ID:           idutils.NewUUID(),
			OrgID:        orgID,
			TargetType:   req.TargetType,
			TargetID:     req.TargetID,
			Title:        req.Title,
			Message:      req.Message,
			Category:     normalizeOptional(req.Category, models.CategoryInfo),
			Severity:     normalizeOptional(req.Severity, models.SeverityLow),
			Source:       models.SourceManual,
			AuthorUserID: principal.UserID,
			Meta:         req.Meta,
			CreatedAt:    now,
		})
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		row = inserted
		return nil
	})
	if err != nil {
		return out, err
	}
	// Author display lookup is best-effort and must not run inside the write TX —
	// a failed SELECT (e.g. schema drift) would abort the whole commit.
	return s.mapDTO(ctx, row), nil
}
