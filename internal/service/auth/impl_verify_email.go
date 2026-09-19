package auth

import (
	"context"
	"errors"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	"github.com/IAmRiteshKoushik/convene-platform/internal/datarepo"
	authrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/jackc/pgx/v5"
)

func (s *impl) VerifyEmail(ctx context.Context, req *models.VerifyEmailRequest) (models.VerifyEmailResponse, error) {
	var (
		userID = idutils.NewUUID()
		resp   models.VerifyEmailResponse
		appErr = custerr.AppError{
			Err:  nil,
			Kind: custerr.ERR_KIND_INTERNAL,
			Code: custerr.ERR_CODE_DEF_INTERNAL,
		}
	)

	err := s.store.InTx(ctx, func(store *datarepo.DataStore) error {
		var err error
		userID, err = store.GetAuthRepo().ConsumeEmailVerification(ctx, authrepo.VerificationChallenge{
			Identifier: authrepo.ChallengeIdentifierMagicLink,
			Purpose:    authrepo.ChallengePurposeVerification,
			Value:      pkg.HashOpaqueToken(req.Secret),
		}, time.Now())
		return err
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return resp, appErr
		}
		return resp, appErr
	}
	resp.UserID = userID

	return resp, nil
}
