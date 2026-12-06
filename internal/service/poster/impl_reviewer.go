package poster

import (
	"context"
	"errors"
	"strings"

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
	if head.Status == models.StatusCancelled {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("reviewers cannot be changed in current status"))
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
	if head.Status == models.StatusCancelled {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("reviewers cannot be changed in current status"))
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

const peopleSearchLimit = 20

func (s *impl) SearchPeople(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	q string,
) (models.SearchPeopleResponse, error) {
	var out models.SearchPeopleResponse
	prOrgID, err := s.prOrgID(ctx)
	if err != nil {
		return out, err
	}
	if err := s.authorize(principal, "poster.write", &prOrgID); err != nil {
		return out, err
	}
	users, err := s.store.GetStaffRepo().ListUsers(ctx)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	needle := strings.ToLower(strings.TrimSpace(q))
	out.People = make([]models.PersonDTO, 0, peopleSearchLimit)
	for i := range users {
		u := users[i]
		if needle != "" &&
			!strings.Contains(strings.ToLower(u.Name), needle) &&
			!strings.Contains(strings.ToLower(u.EmailNormalized), needle) {
			continue
		}
		out.People = append(out.People, models.PersonDTO{
			ID:    u.ID,
			Name:  u.Name,
			Email: u.EmailNormalized,
		})
		if len(out.People) >= peopleSearchLimit {
			break
		}
	}
	return out, nil
}
