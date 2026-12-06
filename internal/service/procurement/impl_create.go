package procurement

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/procurement"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/procurement"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
)

func (s *impl) Create(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	req *models.CreateProcurementRequest,
) (models.ProcurementDTO, error) {
	var out models.ProcurementDTO
	if !s.anyMembership(principal) {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
	}
	financeOrgID, err := s.store.GetProcurementRepo().GetOrganizationBySlug(ctx, models.OrgSlugFinance)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if _, err := s.store.GetProcurementRepo().GetOrganizationByID(ctx, req.VerticalOrgID); err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST).
			SetCustAppError(custerr.SetMessage("vertical org not found"))
	}

	now := nowUTC()
	err = s.inTx(ctx, func(txs *impl) error {
		if req.AmountCents != nil && *req.AmountCents > 0 {
			income, pendingPaise, dispatchedPaise, err := txs.registrationPool(ctx)
			if err != nil {
				return err
			}
			if CommitExceedsIncome(*req.AmountCents, pendingPaise, dispatchedPaise, income) {
				return conflictErr(incomeCapMessage())
			}
		}
		row, err := txs.store.GetProcurementRepo().InsertProcurement(ctx, repo.InsertProcurementParams{
			ID:                idutils.NewUUID(),
			OrgID:             financeOrgID,
			VerticalOrgID:     req.VerticalOrgID,
			VenueID:           req.VenueID,
			EventID:           req.EventID,
			Title:             req.Title,
			Description:       req.Description,
			AmountCents:       req.AmountCents,
			Status:            models.StatusDraft,
			RequestedByUserID: principal.UserID,
			CreatedAt:         now,
			UpdatedAt:         now,
		})
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if err := txs.appendTimeline(ctx, row.ID, models.TimelineCreated, "Procurement created", nil, principal.UserID, now); err != nil {
			return err
		}
		out, err = txs.enrichProcurement(ctx, row)
		return err
	})
	return out, err
}
