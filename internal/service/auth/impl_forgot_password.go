package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	"github.com/IAmRiteshKoushik/convene-platform/internal/datarepo"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/mailer"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/jackc/pgx/v5"
)

func (s *impl) ForgotPassword(ctx context.Context, req *models.ForgotPasswordRequest) error {
	req.Email = textutils.NormalizeEmail(req.Email)

	var delivery *models.VerificationDelivery
	err := s.store.InTx(ctx, func(store *datarepo.DataStore) error {
		candidate, err := store.GetAuthRepo().GetPasswordLoginCandidate(ctx, req.Email)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && !candidate.Eligible) {
			return nil
		}
		if err != nil {
			return err
		}

		issued, challenge, err := newPasswordResetChallenge(candidate.EmailNormalized)
		if err != nil {
			return err
		}
		if err := store.GetAuthRepo().ReplaceEmailVerificationChallenge(ctx, candidate.UserID, candidate.EmailNormalized, challenge, time.Now().UTC()); err != nil {
			return err
		}
		delivery = &issued
		return nil
	})
	if err != nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if delivery == nil {
		return nil
	}

	sender := mailer.Global()
	if sender == nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_SERVICE_UNAVAILABLE).
			SetCustAppError(custerr.SetMessage("smtp is not configured"))
	}
	if err := sender.Send(ctx, mailer.Message{
		To:      delivery.Recipient,
		Subject: "Convene password reset code",
		Body:    fmt.Sprintf("Your password reset code is %s.\n\nThis code expires in 30 minutes.\n", delivery.Secret),
	}); err != nil {
		s.log.Error(ctx, "password reset email failed", logger.Err(err))
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_SERVICE_UNAVAILABLE).
			SetCustAppError(custerr.SetErr(err))
	}
	return nil
}
