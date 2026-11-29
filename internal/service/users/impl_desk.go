package users

import (
	"context"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	regrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/registration"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/users"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/google/uuid"
)

func (s *impl) PatchDesk(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	req *models.PatchRegistrationDeskRequest,
) (models.RegistrationDTO, error) {
	var out models.RegistrationDTO
	if err := req.Validate(); err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage(err.Error()))
	}
	orgID, err := s.registrationOrgID(ctx)
	if err != nil {
		return out, err
	}
	if err := s.allowRegistration(principal, models.PermRegistrationDesk, orgID); err != nil {
		return out, err
	}
	detail := s.allowRegistration(principal, models.PermRegistrationDetail, orgID) == nil

	snap, err := s.store.GetRegistrationRepo().GetRevenue(ctx)
	if err != nil {
		return out, internalErr(err)
	}
	if snap == nil {
		return out, snapshotMissing()
	}

	email := textutils.NormalizeEmail(req.Email)
	row, err := s.store.GetRegistrationRepo().GetByEmail(ctx, email)
	if err != nil {
		return out, internalErr(err)
	}
	if row == nil {
		return out, deskNotFound()
	}

	now := time.Now().UTC()
	applyDeskFlag(req.Present, &row.PresentAt, &row.PresentByUserID, principal.UserID, now)
	applyDeskFlag(req.KitIssued, &row.KitIssuedAt, &row.KitIssuedByUserID, principal.UserID, now)

	updated, err := s.store.GetRegistrationRepo().UpdateDesk(
		ctx,
		email,
		row.PresentAt,
		row.PresentByUserID,
		row.KitIssuedAt,
		row.KitIssuedByUserID,
	)
	if err != nil {
		return out, internalErr(err)
	}
	if updated == nil {
		return out, deskNotFound()
	}

	return s.registrationWithStay(ctx, *updated, detail)
}

func applyDeskFlag(value *bool, at **time.Time, by **uuid.UUID, userID uuid.UUID, now time.Time) {
	if value == nil {
		return
	}
	if *value {
		stamp := now
		id := userID
		*at = &stamp
		*by = &id
		return
	}
	*at = nil
	*by = nil
}

func deskNotFound() error {
	return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST).
		SetCustAppError(custerr.SetMessage("registration not found"))
}

func (s *impl) registrationWithStay(ctx context.Context, row regrepo.Registration, detail bool) (models.RegistrationDTO, error) {
	if !detail {
		return registrationDTO(row, nil, false), nil
	}
	stayByEmail, err := s.stayByEmail(ctx)
	if err != nil {
		return models.RegistrationDTO{}, err
	}
	return registrationDTO(row, stayByEmail[row.EmailNormalized], true), nil
}
