package auth

import (
	"context"
	"errors"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	"github.com/IAmRiteshKoushik/convene-platform/internal/datarepo"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/jackc/pgx/v5"
)

var errLoginRejected = errors.New("login rejected")

func (s *impl) LoginWithEmailPassword(ctx context.Context, req *models.LoginRequest) (models.LoginResponse, error) {
	var (
		resp = models.LoginResponse{}
		now  = time.Now().UTC()
	)

	req.Email = textutils.NormalizeEmail(req.Email)

	issuedSession, session, err := newInitialSession(now)
	if err != nil {
		return resp, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}

	err = s.store.InTx(ctx, func(store *datarepo.DataStore) error {
		candidate, err := store.GetAuthRepo().GetPasswordLoginCandidate(ctx, req.Email)
		if err != nil {
			return err
		}
		if !candidate.Eligible {
			return errLoginRejected
		}

		passwordMatches, err := pkg.VerifyHash(req.Password, candidate.PasswordHash)
		if err != nil {
			return err
		}
		if !passwordMatches {
			return errLoginRejected
		}

		session.UserID = candidate.UserID
		if err := store.GetAuthRepo().CreateInitialSession(ctx, session, now); err != nil {
			return err
		}

		resp.User = models.LoginUser{
			ID:                      candidate.UserID,
			Email:                   candidate.EmailNormalized,
			IsPlatformAdministrator: candidate.IsPlatformAdministrator,
		}
		return nil
	})
	if err != nil {
		// Unknown user, inactive, unverified, or wrong password — not a server fault.
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, errLoginRejected) {
			return resp, custerr.InvalidCredentialsError
		}
		return resp, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}

	resp.Session = issuedSession

	principal := models.AuthenticatedPrincipal{
		UserID:                  resp.User.ID,
		IsPlatformAdministrator: resp.User.IsPlatformAdministrator,
	}
	if err := s.attachGrants(ctx, &principal); err != nil {
		return models.LoginResponse{}, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	resp.User.IsGeneralAdmin = principal.IsGeneralAdmin
	resp.User.Memberships = principal.Memberships
	if resp.User.Memberships == nil {
		resp.User.Memberships = []models.OrgMembershipDTO{}
	}

	return resp, nil
}
