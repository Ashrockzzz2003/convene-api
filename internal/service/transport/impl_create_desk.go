package transport

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/transport"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/transport"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/userprovision"
)

func (s *impl) CreateDesk(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	req *models.CreateTransportRequestBody,
) (models.TransportRequestDTO, error) {
	var out models.TransportRequestDTO
	if err := req.ValidateDeskCreate(); err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage(err.Error()))
	}
	orgID, err := s.transportOrgID(ctx)
	if err != nil {
		return out, err
	}
	if err := s.authorize(principal, "transport.request", &orgID); err != nil {
		return out, err
	}

	email := textutils.NormalizeEmail(req.GuestEmail)
	var dto models.TransportRequestDTO
	var provisionalPassword string
	if err := s.inTx(ctx, func(txs *impl) error {
		requesterID, provisional, err := userprovision.EnsureVerifiedUser(ctx, txs.store, req.GuestName, email)
		if err != nil {
			return err
		}
		provisionalPassword = provisional

		row, err := txs.store.GetTransportRepo().InsertRequest(ctx, repo.InsertRequestParams{
			ID:              idutils.NewUUID(),
			OrgID:           orgID,
			RequesterUserID: &requesterID,
			GuestName:       req.GuestName,
			GuestEmail:      email,
			Notes:           req.Notes,
			Pickup:          scheduleToLeg(req.Pickup, false),
			Drop:            scheduleToLeg(req.Drop, false),
			CreatedAt:       nowUTC(),
		})
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		dto, err = txs.enrichOne(ctx, row)
		return err
	}); err != nil {
		return out, err
	}
	if provisionalPassword != "" {
		dto.ProvisionalPassword = &provisionalPassword
	}
	return dto, nil
}
