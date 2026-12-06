package posterrepo

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/rustfs"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type repoImpl struct {
	dbtx   dbqueries.DBTX
	rustfs *rustfs.Client
	log    *logger.Logger
}

func NewRepo(dbtx dbqueries.DBTX, rustfsClient *rustfs.Client, log *logger.Logger) DataRepo {
	return &repoImpl{
		dbtx:   dbtx,
		rustfs: rustfsClient,
		log:    log.Named(literals.RepoPoster),
	}
}

func (r *repoImpl) GetOrganizationBySlug(ctx context.Context, slug string) (*Org, error) {
	q := dbqueries.New()
	row, err := q.GetOrganizationBySlug(ctx, r.dbtx, slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &Org{ID: row.ID, Slug: row.Slug}, nil
}

func (r *repoImpl) GetUserName(ctx context.Context, userID uuid.UUID) (string, error) {
	q := dbqueries.New()
	row, err := q.GetUserNameByID(ctx, r.dbtx, userID)
	if err != nil {
		return "", err
	}
	return row.Name, nil
}

func (r *repoImpl) InsertPoster(ctx context.Context, p InsertPosterParams) (*Poster, error) {
	q := dbqueries.New()
	row, err := q.InsertPoster(ctx, r.dbtx, &dbqueries.InsertPosterParams{
		ID:                p.ID,
		LineageID:         p.LineageID,
		Version:           int32(p.Version),
		OrgID:             p.OrgID,
		VenueID:           uuidPtr(p.VenueID),
		EventID:           uuidPtr(p.EventID),
		Title:             p.Title,
		Details:           p.Details,
		PosterType:        p.PosterType,
		AudienceType:      textPtr(p.AudienceType),
		Status:            p.Status,
		VenueName:         p.VenueName,
		EventName:         textPtr(p.EventName),
		RequestedByUserID: p.RequestedByUserID,
		AssignedDesigner:  textPtr(p.AssignedDesigner),
		RejectionReason:   textPtr(p.RejectionReason),
		DueAt:             timePtr(p.DueAt),
		CreatedAt:         textutils.ToPgtime(p.CreatedAt),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapPoster(row), nil
}

func (r *repoImpl) GetPosterByID(ctx context.Context, id uuid.UUID) (*Poster, error) {
	q := dbqueries.New()
	row, err := q.GetPosterByID(ctx, r.dbtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapPoster(row), nil
}

func (r *repoImpl) GetHeadByLineageID(ctx context.Context, lineageID uuid.UUID) (*Poster, error) {
	q := dbqueries.New()
	row, err := q.GetPosterHeadByLineageID(ctx, r.dbtx, lineageID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapPoster(row), nil
}

func (r *repoImpl) GetByLineageAndVersion(ctx context.Context, lineageID uuid.UUID, version int) (*Poster, error) {
	q := dbqueries.New()
	row, err := q.GetPosterByLineageAndVersion(ctx, r.dbtx, &dbqueries.GetPosterByLineageAndVersionParams{
		LineageID: lineageID,
		Version:   int32(version),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapPoster(row), nil
}

func (r *repoImpl) ListHeadsByOrg(ctx context.Context, orgID uuid.UUID) ([]Poster, error) {
	q := dbqueries.New()
	rows, err := q.ListPosterHeads(ctx, r.dbtx, orgID)
	if err != nil {
		return nil, err
	}
	return mapPosters(rows), nil
}

func (r *repoImpl) ListHeadsByVenueID(ctx context.Context, venueID uuid.UUID) ([]Poster, error) {
	q := dbqueries.New()
	rows, err := q.ListPosterHeadsByVenueID(ctx, r.dbtx, pgtype.UUID{Bytes: venueID, Valid: true})
	if err != nil {
		return nil, err
	}
	return mapPosters(rows), nil
}

func (r *repoImpl) ListHeadsByEventID(ctx context.Context, eventID uuid.UUID) ([]Poster, error) {
	q := dbqueries.New()
	rows, err := q.ListPosterHeadsByEventID(ctx, r.dbtx, pgtype.UUID{Bytes: eventID, Valid: true})
	if err != nil {
		return nil, err
	}
	return mapPosters(rows), nil
}

func (r *repoImpl) ListVersionsByLineageID(ctx context.Context, lineageID uuid.UUID) ([]Poster, error) {
	q := dbqueries.New()
	rows, err := q.ListPosterVersionsByLineageID(ctx, r.dbtx, lineageID)
	if err != nil {
		return nil, err
	}
	return mapPosters(rows), nil
}

func (r *repoImpl) UpdateHeadStatus(
	ctx context.Context,
	rowID uuid.UUID,
	status, fromStatus string,
	rejectionReason *string,
	now time.Time,
) (*Poster, error) {
	q := dbqueries.New()
	row, err := q.UpdatePosterHeadStatus(ctx, r.dbtx, &dbqueries.UpdatePosterHeadStatusParams{
		ID:              rowID,
		Status:          status,
		RejectionReason: textPtr(rejectionReason),
		UpdatedAt:       textutils.ToPgtime(now),
		FromStatus:      fromStatus,
	})
	if err != nil {
		return nil, err
	}
	return mapPoster(row), nil
}

func (r *repoImpl) InsertAttachment(ctx context.Context, p InsertAttachmentParams) (*Attachment, error) {
	q := dbqueries.New()
	row, err := q.InsertPosterAttachment(ctx, r.dbtx, &dbqueries.InsertPosterAttachmentParams{
		ID:         p.ID,
		PosterID:   p.PosterID,
		Name:       p.Name,
		Kind:       p.Kind,
		StorageKey: p.StorageKey,
		SizeBytes:  int64Ptr(p.SizeBytes),
		Dimensions: textPtr(p.Dimensions),
		UploadedBy: p.UploadedBy,
		CreatedAt:  textutils.ToPgtime(p.CreatedAt),
	})
	if err != nil {
		return nil, err
	}
	return mapAttachment(row), nil
}

func (r *repoImpl) GetAttachmentByIDAndLineage(ctx context.Context, attachmentID, lineageID uuid.UUID) (*Attachment, error) {
	q := dbqueries.New()
	row, err := q.GetPosterAttachmentByIDAndLineage(ctx, r.dbtx, &dbqueries.GetPosterAttachmentByIDAndLineageParams{
		ID:        attachmentID,
		LineageID: lineageID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &Attachment{
		ID:         row.ID,
		PosterID:   row.PosterID,
		Name:       row.Name,
		Kind:       row.Kind,
		StorageKey: row.StorageKey,
		SizeBytes:  fromPgInt8(row.SizeBytes),
		Dimensions: fromPgText(row.Dimensions),
		UploadedBy: row.UploadedBy,
		CreatedAt:  fromPgTime(row.CreatedAt),
	}, nil
}

func (r *repoImpl) ListAttachments(ctx context.Context, posterRowID uuid.UUID) ([]Attachment, error) {
	q := dbqueries.New()
	rows, err := q.ListPosterAttachmentsByPosterID(ctx, r.dbtx, posterRowID)
	if err != nil {
		return nil, err
	}
	out := make([]Attachment, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapAttachment(row))
	}
	return out, nil
}

func (r *repoImpl) InsertComment(ctx context.Context, p InsertCommentParams) (*Comment, error) {
	q := dbqueries.New()
	row, err := q.InsertPosterComment(ctx, r.dbtx, &dbqueries.InsertPosterCommentParams{
		ID:           p.ID,
		PosterID:     p.PosterID,
		AuthorUserID: p.AuthorUserID,
		Body:         p.Body,
		CreatedAt:    textutils.ToPgtime(p.CreatedAt),
	})
	if err != nil {
		return nil, err
	}
	return mapComment(row), nil
}

func (r *repoImpl) ListComments(ctx context.Context, posterRowID uuid.UUID) ([]Comment, error) {
	q := dbqueries.New()
	rows, err := q.ListPosterCommentsByPosterID(ctx, r.dbtx, posterRowID)
	if err != nil {
		return nil, err
	}
	out := make([]Comment, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapComment(row))
	}
	return out, nil
}

func (r *repoImpl) InsertTimeline(ctx context.Context, p InsertTimelineParams) (*TimelineEvent, error) {
	q := dbqueries.New()
	row, err := q.InsertPosterTimeline(ctx, r.dbtx, &dbqueries.InsertPosterTimelineParams{
		ID:          p.ID,
		PosterID:    p.PosterID,
		Kind:        p.Kind,
		Message:     p.Message,
		Detail:      textPtr(p.Detail),
		ActorUserID: p.ActorUserID,
		OccurredAt:  textutils.ToPgtime(p.OccurredAt),
	})
	if err != nil {
		return nil, err
	}
	return mapTimeline(row, 0), nil
}

func (r *repoImpl) ListTimelineByLineage(ctx context.Context, lineageID uuid.UUID) ([]TimelineEvent, error) {
	q := dbqueries.New()
	rows, err := q.ListPosterTimelineByLineageID(ctx, r.dbtx, lineageID)
	if err != nil {
		return nil, err
	}
	out := make([]TimelineEvent, 0, len(rows))
	for _, row := range rows {
		out = append(out, TimelineEvent{
			ID:          row.ID,
			PosterID:    row.PosterID,
			Version:     int(row.Version),
			Kind:        row.Kind,
			Message:     row.Message,
			Detail:      fromPgText(row.Detail),
			ActorUserID: row.ActorUserID,
			OccurredAt:  fromPgTime(row.OccurredAt),
		})
	}
	return out, nil
}

func (r *repoImpl) UploadObject(ctx context.Context, objectKey, contentType string, body io.Reader) (string, error) {
	if r.rustfs == nil {
		return "", fmt.Errorf("object storage is not configured")
	}
	if _, err := r.rustfs.UploadWithPresignedPut(ctx, objectKey, contentType, body); err != nil {
		return "", err
	}
	return objectKey, nil
}

func (r *repoImpl) PresignUpload(ctx context.Context, objectKey, contentType string) (string, string, map[string][]string, time.Time, error) {
	if r.rustfs == nil {
		return "", "", nil, time.Time{}, fmt.Errorf("object storage is not configured")
	}
	out, err := r.rustfs.PresignPut(ctx, objectKey, contentType)
	if err != nil {
		return "", "", nil, time.Time{}, err
	}
	return out.URL, out.Method, map[string][]string(out.Headers), out.ExpiresAt, nil
}

func (r *repoImpl) HeadObject(ctx context.Context, objectKey string) (string, int64, error) {
	if r.rustfs == nil {
		return "", 0, fmt.Errorf("object storage is not configured")
	}
	head, err := r.rustfs.HeadObject(ctx, objectKey)
	if err != nil {
		return "", 0, err
	}
	return head.ContentType, head.ContentLength, nil
}

func (r *repoImpl) PresignDownload(ctx context.Context, objectKey string) (string, time.Time, error) {
	if r.rustfs == nil {
		return "", time.Time{}, fmt.Errorf("object storage is not configured")
	}
	out, err := r.rustfs.PresignGet(ctx, objectKey)
	if err != nil {
		return "", time.Time{}, err
	}
	return out.URL, out.ExpiresAt, nil
}

func mapPosters(rows []*dbqueries.Poster) []Poster {
	out := make([]Poster, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapPoster(row))
	}
	return out
}

func mapPoster(row *dbqueries.Poster) *Poster {
	return &Poster{
		ID:                row.ID,
		LineageID:         row.LineageID,
		Version:           int(row.Version),
		OrgID:             row.OrgID,
		VenueID:           fromPgUUID(row.VenueID),
		EventID:           fromPgUUID(row.EventID),
		Title:             row.Title,
		Details:           row.Details,
		PosterType:        row.PosterType,
		AudienceType:      fromPgText(row.AudienceType),
		Status:            row.Status,
		VenueName:         row.VenueName,
		EventName:         fromPgText(row.EventName),
		RequestedByUserID: row.RequestedByUserID,
		AssignedDesigner:  fromPgText(row.AssignedDesigner),
		RejectionReason:   fromPgText(row.RejectionReason),
		DueAt:             fromPgTimePtr(row.DueAt),
		CreatedAt:         fromPgTime(row.CreatedAt),
		UpdatedAt:         fromPgTime(row.UpdatedAt),
	}
}

func mapAttachment(row *dbqueries.PosterAttachment) *Attachment {
	return &Attachment{
		ID:         row.ID,
		PosterID:   row.PosterID,
		Name:       row.Name,
		Kind:       row.Kind,
		StorageKey: row.StorageKey,
		SizeBytes:  fromPgInt8(row.SizeBytes),
		Dimensions: fromPgText(row.Dimensions),
		UploadedBy: row.UploadedBy,
		CreatedAt:  fromPgTime(row.CreatedAt),
	}
}

func mapComment(row *dbqueries.PosterComment) *Comment {
	return &Comment{
		ID:           row.ID,
		PosterID:     row.PosterID,
		AuthorUserID: row.AuthorUserID,
		Body:         row.Body,
		CreatedAt:    fromPgTime(row.CreatedAt),
	}
}

func mapTimeline(row *dbqueries.PosterTimeline, version int) *TimelineEvent {
	return &TimelineEvent{
		ID:          row.ID,
		PosterID:    row.PosterID,
		Version:     version,
		Kind:        row.Kind,
		Message:     row.Message,
		Detail:      fromPgText(row.Detail),
		ActorUserID: row.ActorUserID,
		OccurredAt:  fromPgTime(row.OccurredAt),
	}
}

func uuidPtr(id *uuid.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *id, Valid: true}
}

func fromPgUUID(u pgtype.UUID) *uuid.UUID {
	if !u.Valid {
		return nil
	}
	id := uuid.UUID(u.Bytes)
	return &id
}

func textPtr(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func fromPgText(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	s := t.String
	return &s
}

func timePtr(t *time.Time) pgtype.Timestamp {
	if t == nil {
		return pgtype.Timestamp{}
	}
	return textutils.ToPgtime(*t)
}

func fromPgTime(t pgtype.Timestamp) time.Time {
	if !t.Valid {
		return time.Time{}
	}
	return t.Time
}

func fromPgTimePtr(t pgtype.Timestamp) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

func int64Ptr(n *int64) pgtype.Int8 {
	if n == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *n, Valid: true}
}

func fromPgInt8(n pgtype.Int8) *int64 {
	if !n.Valid {
		return nil
	}
	v := n.Int64
	return &v
}
