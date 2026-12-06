package statusupdate

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/google/uuid"
)

func (s *impl) Delete(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
) error {
	existing, err := s.store.GetStatusUpdateRepo().GetByID(ctx, id)
	if err != nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if existing == nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	if err := s.authorize(principal, "status.write", &existing.OrgID); err != nil {
		return err
	}
	if err := rejectIfAIGenerated(existing.Source); err != nil {
		return err
	}
	return s.inTx(ctx, func(txs *impl) error {
		if err := txs.store.GetStatusUpdateRepo().Delete(ctx, id); err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		return nil
	})
}
