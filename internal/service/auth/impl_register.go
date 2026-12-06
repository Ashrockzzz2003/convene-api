package auth

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	authrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
)

func (s *impl) Register(ctx context.Context, req *models.RegisterRequest) (models.RegisterResponse, error) {
	var (
		err    error
		resp   models.RegisterResponse
		appErr = custerr.AppError{
			Err:  nil,
			Code: custerr.ERR_CODE_DEF_INTERNAL,
			Kind: custerr.ERR_KIND_INTERNAL,
		}
	)

	req.Password, err = pkg.Hash(req.Password)
	if err != nil {
		appErr.Err = err
		return resp, appErr
	}

	req.Email = textutils.NormalizeEmail(req.Email)
	delivery, challenge, err := newVerificationChallenge(req.Email)
	if err != nil {
		appErr.Err = err
		return resp, err
	}

	userID := idutils.NewUUID()
	err = s.inTx(ctx, func(txs *impl) error {
		return txs.store.GetAuthRepo().Register(ctx, authrepo.Registration{
			UserID:          userID,
			IdentityID:      idutils.NewUUID(),
			Name:            req.Name,
			EmailNormalized: req.Email,
			PasswordHash:    req.Password,
			Challenge:       challenge,
		})
	})
	if err != nil {
		return resp, err
	}

	resp.UserID = userID
	resp.Delivery = delivery

	return resp, nil
}
