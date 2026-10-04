package transport

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/transport"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/transport"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
)

func (s *impl) GetSelf(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
) (*models.TransportRequestDTO, error) {
	row, err := s.store.GetTransportRepo().GetActiveByRequester(ctx, principal.UserID)
	if err != nil {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if row == nil {
		return nil, nil
	}
	dto, err := s.enrichOne(ctx, row)
	if err != nil {
		return nil, err
	}
	return &dto, nil
}

func (s *impl) CreateSelf(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	req *models.CreateTransportRequestBody,
) (models.TransportRequestDTO, error) {
	var out models.TransportRequestDTO
	if err := req.ValidateGuest(); err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage(err.Error()))
	}
	orgID, err := s.transportOrgID(ctx)
	if err != nil {
		return out, err
	}
	active, err := s.store.GetTransportRepo().GetActiveByRequester(ctx, principal.UserID)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if active != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("you already have an active cab request"))
	}
	uid := principal.UserID
	email := textutils.NormalizeEmail(req.GuestEmail)
	if email == "" {
		email = textutils.NormalizeEmail(principal.Email)
	}
	if email == "" {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("guest_email is required"))
	}
	err = s.inTx(ctx, func(txs *impl) error {
		row, err := txs.store.GetTransportRepo().InsertRequest(ctx, repo.InsertRequestParams{
			ID:              idutils.NewUUID(),
			OrgID:           orgID,
			RequesterUserID: &uid,
			GuestName:       req.GuestName,
			GuestEmail:      email,
			Notes:           req.Notes,
			Pickup:          scheduleToLeg(req.Pickup, true),
			Drop:            scheduleToLeg(req.Drop, true),
			CreatedAt:       nowUTC(),
		})
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		out, err = txs.enrichOne(ctx, row)
		return err
	})
	return out, err
}
