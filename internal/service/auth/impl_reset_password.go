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
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/jackc/pgx/v5"
)

func (s *impl) ResetPassword(ctx context.Context, req *models.ResetPasswordRequest) error {
	passwordHash, err := pkg.Hash(req.Password)
	if err != nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}

	req.Email = textutils.NormalizeEmail(req.Email)
	now := time.Now().UTC()
	err = s.store.InTx(ctx, func(store *datarepo.DataStore) error {
		userID, err := store.GetAuthRepo().ConsumePasswordReset(ctx, authrepo.VerificationChallenge{
			Identifier: authrepo.ChallengeIdentifierOtp,
			Purpose:    authrepo.ChallengePurposePasswordReset,
			Value:      passwordResetCodeHash(req.Email, req.Code),
		}, now)
		if err != nil {
			return err
		}
		if err := store.GetAuthRepo().UpdatePasswordHash(ctx, userID, passwordHash); err != nil {
			return err
		}
		return store.GetAuthRepo().ClearDemoPassword(ctx, userID)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("reset code is invalid or expired"))
	}
	if err != nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	return nil
}
