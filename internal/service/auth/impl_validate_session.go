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

func (s *impl) ValidateSession(ctx context.Context, token string) (models.AuthenticatedPrincipal, error) {
	var (
		resp   = models.AuthenticatedPrincipal{}
		appErr = custerr.AppError{
			Kind: custerr.ERR_KIND_INTERNAL,
			Code: custerr.ERR_CODE_DEF_INTERNAL,
		}
	)

	session, err := s.store.GetAuthRepo().GetActiveSessionByTokenHash(ctx, pkg.HashOpaqueToken(token), time.Now().UTC())
	if errors.Is(err, pgx.ErrNoRows) {
		return resp, appErr
	}
	if err != nil {
		return models.AuthenticatedPrincipal{}, err
	}
	resp.UserID = session.UserID
	resp.SessionID = session.ID
	resp.Audience = session.Audience
	resp.Email = session.EmailNormalized
	resp.IsPlatformAdministrator = session.IsPlatformAdministrator

	return resp, nil
}
