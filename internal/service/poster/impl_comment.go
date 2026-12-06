package poster

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/poster"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/poster"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/google/uuid"
)

func (s *impl) ListComments(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	lineageID uuid.UUID,
) (models.ListCommentsResponse, error) {
	var out models.ListCommentsResponse
	head, err := s.requireHead(ctx, lineageID)
	if err != nil {
		return out, err
	}
	if err := s.authorizeRead(ctx, principal, head); err != nil {
		return out, err
	}
	comments, err := s.store.GetPosterRepo().ListComments(ctx, head.ID)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	out.Comments = make([]models.CommentDTO, 0, len(comments))
	for _, c := range comments {
		name, email := s.lookupUserDisplay(ctx, c.AuthorUserID)
		out.Comments = append(out.Comments, models.CommentDTO{
			ID:           c.ID,
			AuthorUserID: c.AuthorUserID,
			AuthorName:   name,
			AuthorEmail:  email,
			Body:         c.Body,
			CreatedAt:    c.CreatedAt,
		})
	}
	return out, nil
}

func (s *impl) CreateComment(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	lineageID uuid.UUID,
	req *models.CreateCommentRequest,
) (models.CommentDTO, error) {
	var out models.CommentDTO
	head, err := s.requireHead(ctx, lineageID)
	if err != nil {
		return out, err
	}
	if err := s.authorize(principal, "poster.write", &head.OrgID); err != nil {
		return out, err
	}
	now := nowUTC()
	err = s.inTx(ctx, func(txs *impl) error {
		row, err := txs.store.GetPosterRepo().InsertComment(ctx, repo.InsertCommentParams{
			ID:           idutils.NewUUID(),
			PosterID:     head.ID,
			AuthorUserID: principal.UserID,
			Body:         req.Body,
			CreatedAt:    now,
		})
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if err := txs.appendTimeline(ctx, head.ID, models.TimelineCommentAdded, "Comment added", nil, principal.UserID, now); err != nil {
			return err
		}
		name, email := txs.lookupUserDisplay(ctx, principal.UserID)
		out = models.CommentDTO{
			ID:           row.ID,
			AuthorUserID: row.AuthorUserID,
			AuthorName:   name,
			AuthorEmail:  email,
			Body:         row.Body,
			CreatedAt:    row.CreatedAt,
		}
		return nil
	})
	return out, err
}

func (s *impl) ListTimeline(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	lineageID uuid.UUID,
) (models.ListTimelineResponse, error) {
	var out models.ListTimelineResponse
	head, err := s.requireHead(ctx, lineageID)
	if err != nil {
		return out, err
	}
	if err := s.authorizeRead(ctx, principal, head); err != nil {
		return out, err
	}
	rows, err := s.store.GetPosterRepo().ListTimelineByLineage(ctx, lineageID)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	out.Timeline = s.mapTimeline(ctx, rows)
	return out, nil
}
