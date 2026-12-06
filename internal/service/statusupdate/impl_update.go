package statusupdate

import (
	"context"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/statusupdate"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/statusupdate"
	"github.com/google/uuid"
)

func (s *impl) Update(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
	req *models.UpdateStatusUpdateRequest,
) (models.StatusUpdateDTO, error) {
	var out models.StatusUpdateDTO
	existing, err := s.store.GetStatusUpdateRepo().GetByID(ctx, id)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if existing == nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	if err := s.authorize(principal, "status.write", &existing.OrgID); err != nil {
		return out, err
	}
	if err := rejectIfAIGenerated(existing.Source); err != nil {
		return out, err
	}

	title := existing.Title
	if req.Title != nil {
		title = req.Title
	}
	message := existing.Message
	if req.Message != nil {
		message = *req.Message
	}
	category := existing.Category
	if req.Category != nil {
		category = normalizeOptional(req.Category, existing.Category)
	}
	severity := existing.Severity
	if req.Severity != nil {
		severity = normalizeOptional(req.Severity, existing.Severity)
	}
	meta := existing.Meta
	if len(req.Meta) > 0 && string(req.Meta) != "null" {
		meta = req.Meta
	}

	err = s.inTx(ctx, func(txs *impl) error {
		row, err := txs.store.GetStatusUpdateRepo().Update(ctx, repo.UpdateParams{
			ID:        id,
			Title:     title,
			Message:   message,
			Category:  category,
			Severity:  severity,
			Meta:      meta,
			UpdatedAt: time.Now().UTC(),
		})
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if row == nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
		out = txs.mapDTO(ctx, row)
		return nil
	})
	return out, err
}
