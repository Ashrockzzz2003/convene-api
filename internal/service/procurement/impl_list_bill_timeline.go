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
	lineageID uuid.UUID,
) ([]models.TimelineDTO, error) {
	bill, err := s.requireBillHead(ctx, lineageID)
	if err != nil {
		return nil, err
	}
	row, err := s.requireProcurement(ctx, bill.ProcurementID)
	if err != nil {
		return nil, err
	}
	if err := s.authorizeRead(principal, row); err != nil {
		return nil, err
	}
	rows, err := s.store.GetProcurementRepo().ListBillTimelineByLineageID(ctx, lineageID)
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
