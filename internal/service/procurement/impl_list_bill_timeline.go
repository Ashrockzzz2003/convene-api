package procurement

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/procurement"
	"github.com/google/uuid"
)

func (s *impl) ListBillTimeline(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	billID uuid.UUID,
) ([]models.TimelineDTO, error) {
	bill, err := s.store.GetProcurementRepo().GetBillByID(ctx, billID)
	if err != nil || bill == nil {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	row, err := s.requireProcurement(ctx, bill.ProcurementID)
	if err != nil {
		return nil, err
	}
	if err := s.authorizeRead(principal, row); err != nil {
		return nil, err
	}
	rows, err := s.store.GetProcurementRepo().ListBillTimeline(ctx, billID)
	if err != nil {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	out := make([]models.TimelineDTO, 0, len(rows))
	for _, t := range rows {
		name, email := s.lookupUserDisplay(ctx, t.ActorUserID)
		out = append(out, models.TimelineDTO{
			ID: t.ID, Kind: t.Kind, Message: t.Message, Detail: t.Detail,
			ActorUserID: t.ActorUserID, ActorName: name, ActorEmail: email, OccurredAt: t.OccurredAt,
		})
	}
	return out, nil
}
