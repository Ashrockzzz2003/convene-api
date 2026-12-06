package auth

import (
	"context"
	"errors"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	"github.com/IAmRiteshKoushik/convene-platform/internal/datarepo"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/jackc/pgx/v5"
)

func (s *impl) ResendEmailVerification(ctx context.Context, req *models.ResendEmailVerificationRequest) (models.ResendEmailVerificationResponse, error) {
	var (
		resp   models.ResendEmailVerificationResponse
		appErr = custerr.AppError{
			Kind: custerr.ERR_KIND_INTERNAL,
			Code: custerr.ERR_CODE_DEF_INTERNAL,
		}
	)

	req.Email = textutils.NormalizeEmail(req.Email)
	var delivery *models.VerificationDelivery
	err := s.store.InTx(ctx, func(store *datarepo.DataStore) error {
		result, err := store.GetAuthRepo().GetResendEligibility(ctx, req.Email)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if !result.Eligible {
			return nil
		}

		candidate, challenge, err := newVerificationChallenge(result.EmailNormalized)
		if err != nil {
			return err
		}

		if err := store.GetAuthRepo().ReplaceEmailVerificationChallenge(ctx, result.UserID, result.EmailNormalized, challenge, time.Now()); err != nil {
			return err
		}

		delivery = &candidate
		return nil
	})
	if err != nil {
		appErr.Err = err
		return resp, appErr
	}
	resp.Delivery = delivery

	return resp, nil
}
