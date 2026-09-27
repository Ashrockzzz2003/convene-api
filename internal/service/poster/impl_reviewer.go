package poster

import (
	"context"
	"errors"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	approvalrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/approval"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/poster"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *impl) AddReviewers(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	lineageID uuid.UUID,
	req *models.AddReviewersRequest,
) (models.PosterDTO, error) {
	var out models.PosterDTO
	head, err := s.requireHead(ctx, lineageID)
	if err != nil {
		return out, err
	}
	if err := s.authorize(principal, "poster.write", &head.OrgID); err != nil {
		return out, err
	}
	err = s.inTx(ctx, func(txs *impl) error {
		if err := txs.ensurePosterCase(ctx, head.OrgID, lineageID, head.RequestedByUserID); err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		err := txs.approvalEngine().AddOptional(ctx, approvalrepo.SubjectPoster, lineageID, req.UserIDs)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				out, err = txs.enrichDetail(ctx, head)
				return err
			}
			return err
		}
		out, err = txs.enrichDetail(ctx, head)
		return err
	})
	return out, err
}

func (s *impl) RemoveReviewer(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	lineageID, userID uuid.UUID,
) (models.PosterDTO, error) {
	var out models.PosterDTO
	head, err := s.requireHead(ctx, lineageID)
	if err != nil {
		return out, err
	}
	if err := s.authorize(principal, "poster.write", &head.OrgID); err != nil {
		return out, err
	}
	err = s.inTx(ctx, func(txs *impl) error {
		n, err := txs.approvalEngine().RemoveOptional(ctx, approvalrepo.SubjectPoster, lineageID, userID)
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if n == 0 {
			return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST).
				SetCustAppError(custerr.SetMessage("optional pending reviewer not found"))
		}
		out, err = txs.enrichDetail(ctx, head)
		return err
	})
	return out, err
}
