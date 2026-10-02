package procurement

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/procurement"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/google/uuid"
)

func (s *impl) ListComments(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID) ([]models.CommentDTO, error) {
	row, err := s.requireProcurement(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.authorizeRead(principal, row); err != nil {
		return nil, err
	}
	comments, err := s.store.GetProcurementRepo().ListComments(ctx, id)
	if err != nil {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	out := make([]models.CommentDTO, 0, len(comments))
	for _, c := range comments {
		name, email := s.lookupUserDisplay(ctx, c.AuthorUserID)
		out = append(out, models.CommentDTO{
			ID: c.ID, AuthorUserID: c.AuthorUserID, AuthorName: name, AuthorEmail: email,
			Body: c.Body, CreatedAt: c.CreatedAt,
		})
	}
	return out, nil
}

func (s *impl) AddComment(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID, req *models.CommentRequest) (models.CommentDTO, error) {
	var out models.CommentDTO
	row, err := s.requireProcurement(ctx, id)
	if err != nil {
		return out, err
	}
	if !s.canAuthorize(principal, "procurement.comment", &row.OrgID) &&
		!s.canAuthorize(principal, "procurement.comment", &row.VerticalOrgID) &&
		row.RequestedByUserID != principal.UserID {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
	}
	now := nowUTC()
	err = s.inTx(ctx, func(txs *impl) error {
		c, err := txs.store.GetProcurementRepo().InsertComment(ctx, idutils.NewUUID(), id, principal.UserID, req.Body, now)
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if err := txs.appendTimeline(ctx, id, models.TimelineCommentAdded, "Comment added", nil, principal.UserID, now); err != nil {
			return err
		}
		name, email := txs.lookupUserDisplay(ctx, principal.UserID)
		out = models.CommentDTO{
			ID: c.ID, AuthorUserID: c.AuthorUserID, AuthorName: name, AuthorEmail: email,
			Body: c.Body, CreatedAt: c.CreatedAt,
		}
		return nil
	})
	return out, err
}

func (s *impl) DeleteComment(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id, commentID uuid.UUID) error {
	row, err := s.requireProcurement(ctx, id)
	if err != nil {
		return err
	}
	if !s.canAuthorize(principal, "procurement.comment", &row.OrgID) && row.RequestedByUserID != principal.UserID {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
	}
	return s.inTx(ctx, func(txs *impl) error {
		n, err := txs.store.GetProcurementRepo().SoftDeleteComment(ctx, commentID, id, nowUTC())
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if n == 0 {
			return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}
		return nil
	})
}

func (s *impl) ListTimeline(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID) ([]models.TimelineDTO, error) {
	row, err := s.requireProcurement(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.authorizeRead(principal, row); err != nil {
		return nil, err
	}
	rows, err := s.store.GetProcurementRepo().ListTimeline(ctx, id)
	if err != nil {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	out := make([]models.TimelineDTO, 0, len(rows))
	for _, t := range rows {
		name, email := s.lookupUserDisplay(ctx, t.ActorUserID)
		out = append(out, models.TimelineDTO{
			ID: t.ID, Kind: t.Kind, Message: t.Message, Detail: t.Detail,
			ActorUserID: t.ActorUserID, ActorName: name, ActorEmail: email, OccurredAt: t.OccurredAt,
		})
	}
	return out, nil
}
