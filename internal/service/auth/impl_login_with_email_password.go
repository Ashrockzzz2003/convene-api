package auth

import (
	"context"
	"errors"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg"
	"github.com/jackc/pgx/v5"
)

func (s *impl) LoginWithEmailPassword(ctx context.Context, req *models.LoginRequest) (models.LoginResponse, error) {
	var (
		resp   = models.LoginResponse{}
		now    = time.Now().UTC()
		appErr = custerr.AppError{
			Err:  nil,
			Code: custerr.ERR_CODE_DEF_INTERNAL,
			Kind: custerr.ERR_KIND_INTERNAL,
		}
	)

	issuedSession, session, err := newInitialSession(now)
	if err != nil {
		return resp, appErr
	}

	candidate, err := s.store.GetAuthRepo().GetPasswordLoginCandidate(ctx, req.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return resp, appErr
	}
	if err != nil {
		appErr.Err = err
		return resp, appErr
	}

	if !candidate.Eligible {
		return resp, appErr
	}

	passwordMatches, err := pkg.VerifyHash(req.Password, candidate.PasswordHash)
	if err != nil {
		appErr.Err = err
		appErr.Code = custerr.ERR_CODE_DEF_INTERNAL
		appErr.Kind = custerr.ERR_KIND_INTERNAL
		return resp, appErr
	}
	if !passwordMatches {
		return resp, appErr
	}
	session.UserID = candidate.UserID
	resp.Session = issuedSession

	return resp, nil
}
