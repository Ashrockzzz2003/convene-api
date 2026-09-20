package poster

import (
	"context"
	"errors"

	approvalrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/approval"
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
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
	if err := s.ensurePosterCase(ctx, head.OrgID, lineageID, head.RequestedByUserID); err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	err = s.approvalEngine().AddOptional(ctx, approvalrepo.SubjectPoster, lineageID, req.UserIDs)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return s.enrichDetail(ctx, head)
		}
		return out, err
	}
	return s.enrichDetail(ctx, head)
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
	n, err := s.approvalEngine().RemoveOptional(ctx, approvalrepo.SubjectPoster, lineageID, userID)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if n == 0 {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST).
			SetCustAppError(custerr.SetMessage("optional pending reviewer not found"))
	}
	return s.enrichDetail(ctx, head)
}
