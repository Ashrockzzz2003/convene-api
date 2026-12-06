package procurementrepo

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
	return &repoImpl{dbtx: dbtx, rustfs: rustfsClient, log: log.Named(literals.RepoProcurement)}
}

func (r *repoImpl) GetOrganizationBySlug(ctx context.Context, slug string) (uuid.UUID, error) {
	q := dbqueries.New()
	row, err := q.GetOrganizationBySlug(ctx, r.dbtx, slug)
	if err != nil {
		return uuid.Nil, err
	}
	return row.ID, nil
}

func (r *repoImpl) GetOrganizationByID(ctx context.Context, id uuid.UUID) (string, error) {
	q := dbqueries.New()
	row, err := q.GetOrganizationByID(ctx, r.dbtx, id)
	if err != nil {
		return "", err
	}
	return row.Slug, nil
}

func (r *repoImpl) GetUserName(ctx context.Context, userID uuid.UUID) (string, error) {
	q := dbqueries.New()
	row, err := q.GetUserNameByID(ctx, r.dbtx, userID)
	if err != nil {
		return "", err
	}
	return row.Name, nil
}

func (r *repoImpl) InsertProcurement(ctx context.Context, p InsertProcurementParams) (*Procurement, error) {
	q := dbqueries.New()
	row, err := q.InsertProcurement(ctx, r.dbtx, &dbqueries.InsertProcurementParams{
		ID:                p.ID,
		OrgID:             p.OrgID,
		VerticalOrgID:     p.VerticalOrgID,
		VenueID:           uuidPtr(p.VenueID),
		EventID:           uuidPtr(p.EventID),
		Title:             p.Title,
		Description:       p.Description,
		AmountCents:       int8Ptr(p.AmountCents),
		Status:            p.Status,
		RequestedByUserID: p.RequestedByUserID,
		RejectionReason:   pgtype.Text{},
		CreatedAt:         timeVal(p.CreatedAt),
		UpdatedAt:         timeVal(p.UpdatedAt),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapProcurement(row), nil
}

func (r *repoImpl) GetProcurementByID(ctx context.Context, id uuid.UUID) (*Procurement, error) {
	q := dbqueries.New()
	row, err := q.GetProcurementByID(ctx, r.dbtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapProcurement(row), nil
}

func (r *repoImpl) ListProcurements(ctx context.Context, limit, offset int32) ([]Procurement, error) {
	q := dbqueries.New()
	rows, err := q.ListProcurements(ctx, r.dbtx, &dbqueries.ListProcurementsParams{Limit: limit, Offset: offset})
	if err != nil {
		return nil, err
	}
	out := make([]Procurement, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapProcurement(row))
	}
	return out, nil
}

func (r *repoImpl) UpdateProcurement(ctx context.Context, p UpdateProcurementParams) (*Procurement, error) {
	q := dbqueries.New()
	row, err := q.UpdateProcurement(ctx, r.dbtx, &dbqueries.UpdateProcurementParams{
		ID:            p.ID,
		Title:         p.Title,
		Description:   p.Description,
		AmountCents:   int8Ptr(p.AmountCents),
		VenueID:       uuidPtr(p.VenueID),
		EventID:       uuidPtr(p.EventID),
		VerticalOrgID: p.VerticalOrgID,
		UpdatedAt:     timeVal(p.UpdatedAt),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapProcurement(row), nil
}

func (r *repoImpl) UpdateProcurementStatus(ctx context.Context, id uuid.UUID, status, fromStatus string, reason *string, now time.Time) (*Procurement, error) {
	q := dbqueries.New()
	row, err := q.UpdateProcurementStatus(ctx, r.dbtx, &dbqueries.UpdateProcurementStatusParams{
		ID:              id,
		Status:          status,
		RejectionReason: textPtr(reason),
		UpdatedAt:       timeVal(now),
		FromStatus:      fromStatus,
	})
	if err != nil {
		return nil, err
	}
	return mapProcurement(row), nil
}

func (r *repoImpl) SetProcurementDispatch(ctx context.Context, id uuid.UUID, dispatchedCents int64, dispatchedAt, now time.Time) (*Procurement, error) {
	q := dbqueries.New()
	row, err := q.SetProcurementDispatch(ctx, r.dbtx, &dbqueries.SetProcurementDispatchParams{
		ID:              id,
		DispatchedCents: int8Ptr(&dispatchedCents),
		DispatchedAt:    timeVal(dispatchedAt),
		UpdatedAt:       timeVal(now),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapProcurement(row), nil
}

func (r *repoImpl) ClearProcurementDispatch(ctx context.Context, id uuid.UUID, now time.Time) (*Procurement, error) {
	q := dbqueries.New()
	row, err := q.ClearProcurementDispatch(ctx, r.dbtx, &dbqueries.ClearProcurementDispatchParams{
		ID:        id,
		UpdatedAt: timeVal(now),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapProcurement(row), nil
}

func (r *repoImpl) ListApprovedProcurementPools(ctx context.Context) ([]ProcurementPool, error) {
	q := dbqueries.New()
	rows, err := q.ListApprovedProcurementPools(ctx, r.dbtx)
	if err != nil {
		return nil, err
	}
	out := make([]ProcurementPool, 0, len(rows))
	for _, row := range rows {
		out = append(out, ProcurementPool{
			ID:                row.ID,
			AmountCents:       fromPgInt8(row.AmountCents),
			DispatchedCents:   fromPgInt8(row.DispatchedCents),
			ReceiptTotalCents: row.ReceiptTotalCents,
			BillHeadCount:     int(row.BillHeadCount),
		})
	}
	return out, nil
}

func (r *repoImpl) InsertComment(ctx context.Context, id, procurementID, author uuid.UUID, body string, now time.Time) (*Comment, error) {
	q := dbqueries.New()
	row, err := q.InsertProcurementComment(ctx, r.dbtx, &dbqueries.InsertProcurementCommentParams{
		ID:            id,
		ProcurementID: procurementID,
		AuthorUserID:  author,
		Body:          body,
		CreatedAt:     timeVal(now),
	})
	if err != nil {
		return nil, err
	}
	return &Comment{
		ID:            row.ID,
		ProcurementID: row.ProcurementID,
		AuthorUserID:  row.AuthorUserID,
		Body:          row.Body,
		CreatedAt:     fromPgTime(row.CreatedAt),
	}, nil
}

func (r *repoImpl) ListComments(ctx context.Context, procurementID uuid.UUID) ([]Comment, error) {
	q := dbqueries.New()
	rows, err := q.ListProcurementComments(ctx, r.dbtx, procurementID)
	if err != nil {
		return nil, err
	}
	out := make([]Comment, 0, len(rows))
	for _, row := range rows {
		out = append(out, Comment{
			ID:            row.ID,
			ProcurementID: row.ProcurementID,
			AuthorUserID:  row.AuthorUserID,
			Body:          row.Body,
			CreatedAt:     fromPgTime(row.CreatedAt),
		})
	}
	return out, nil
}

func (r *repoImpl) SoftDeleteComment(ctx context.Context, commentID, procurementID uuid.UUID, now time.Time) (int64, error) {
	q := dbqueries.New()
	return q.SoftDeleteProcurementComment(ctx, r.dbtx, &dbqueries.SoftDeleteProcurementCommentParams{
		ID:            commentID,
		ProcurementID: procurementID,
		DeletedAt:     timePtr(now),
	})
}

func (r *repoImpl) InsertTimeline(ctx context.Context, id, procurementID uuid.UUID, kind, message string, detail *string, actor uuid.UUID, at time.Time) (*TimelineEvent, error) {
	q := dbqueries.New()
	row, err := q.InsertProcurementTimeline(ctx, r.dbtx, &dbqueries.InsertProcurementTimelineParams{
		ID:            id,
		ProcurementID: procurementID,
		Kind:          kind,
		Message:       message,
		Detail:        textPtr(detail),
		ActorUserID:   actor,
		OccurredAt:    timeVal(at),
	})
	if err != nil {
		return nil, err
	}
	return &TimelineEvent{
		ID:            row.ID,
		ProcurementID: row.ProcurementID,
		Kind:          row.Kind,
		Message:       row.Message,
		Detail:        fromPgText(row.Detail),
		ActorUserID:   row.ActorUserID,
		OccurredAt:    fromPgTime(row.OccurredAt),
	}, nil
}

func (r *repoImpl) ListTimeline(ctx context.Context, procurementID uuid.UUID) ([]TimelineEvent, error) {
	q := dbqueries.New()
	rows, err := q.ListProcurementTimeline(ctx, r.dbtx, procurementID)
	if err != nil {
		return nil, err
	}
	out := make([]TimelineEvent, 0, len(rows))
	for _, row := range rows {
		out = append(out, TimelineEvent{
			ID:            row.ID,
			ProcurementID: row.ProcurementID,
			Kind:          row.Kind,
			Message:       row.Message,
			Detail:        fromPgText(row.Detail),
			ActorUserID:   row.ActorUserID,
			OccurredAt:    fromPgTime(row.OccurredAt),
		})
	}
	return out, nil
}

func (r *repoImpl) InsertBillTimeline(ctx context.Context, id, billID uuid.UUID, kind, message string, detail *string, actor uuid.UUID, at time.Time) (*BillTimelineEvent, error) {
	q := dbqueries.New()
	row, err := q.InsertBillTimeline(ctx, r.dbtx, &dbqueries.InsertBillTimelineParams{
		ID:          id,
		BillID:      billID,
		Kind:        kind,
		Message:     message,
		Detail:      textPtr(detail),
		ActorUserID: actor,
		OccurredAt:  timeVal(at),
	})
	if err != nil {
		return nil, err
	}
	return &BillTimelineEvent{
		ID:          row.ID,
		BillID:      row.BillID,
		Kind:        row.Kind,
		Message:     row.Message,
		Detail:      fromPgText(row.Detail),
		ActorUserID: row.ActorUserID,
		OccurredAt:  fromPgTime(row.OccurredAt),
	}, nil
}

func (r *repoImpl) ListBillTimeline(ctx context.Context, billID uuid.UUID) ([]BillTimelineEvent, error) {
	q := dbqueries.New()
	rows, err := q.ListBillTimeline(ctx, r.dbtx, billID)
	if err != nil {
		return nil, err
	}
	out := make([]BillTimelineEvent, 0, len(rows))
	for _, row := range rows {
		out = append(out, BillTimelineEvent{
			ID:          row.ID,
			BillID:      row.BillID,
			Kind:        row.Kind,
			Message:     row.Message,
			Detail:      fromPgText(row.Detail),
			ActorUserID: row.ActorUserID,
			OccurredAt:  fromPgTime(row.OccurredAt),
		})
	}
	return out, nil
}

func (r *repoImpl) InsertBill(ctx context.Context, p InsertBillParams) (*Bill, error) {
	q := dbqueries.New()
	row, err := q.InsertBill(ctx, r.dbtx, &dbqueries.InsertBillParams{
		ID:               p.ID,
		LineageID:        p.LineageID,
		Version:          int32(p.Version),
		ProcurementID:    p.ProcurementID,
		OrgID:            p.OrgID,
		VerticalOrgID:    p.VerticalOrgID,
		FileName:         p.FileName,
		FileType:         p.FileType,
		StorageKey:       p.StorageKey,
		SizeBytes:        int8Ptr(p.SizeBytes),
		AmountCents:      int8Ptr(p.AmountCents),
		Status:           p.Status,
		UploadedByUserID: p.UploadedByUserID,
		RejectionReason:  pgtype.Text{},
		CreatedAt:        timeVal(p.CreatedAt),
		UpdatedAt:        timeVal(p.UpdatedAt),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapBill(row), nil
}

func (r *repoImpl) GetBillByID(ctx context.Context, id uuid.UUID) (*Bill, error) {
	q := dbqueries.New()
	row, err := q.GetBillByID(ctx, r.dbtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapBill(row), nil
}

func (r *repoImpl) GetBillHeadByLineageID(ctx context.Context, lineageID uuid.UUID) (*Bill, error) {
	q := dbqueries.New()
	row, err := q.GetBillHeadByLineageID(ctx, r.dbtx, lineageID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapBill(row), nil
}

func (r *repoImpl) GetBillByLineageAndVersion(ctx context.Context, lineageID uuid.UUID, version int) (*Bill, error) {
	q := dbqueries.New()
	row, err := q.GetBillByLineageAndVersion(ctx, r.dbtx, &dbqueries.GetBillByLineageAndVersionParams{
		LineageID: lineageID,
		Version:   int32(version),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapBill(row), nil
}

func (r *repoImpl) ListBillHeadsByProcurementID(ctx context.Context, procurementID uuid.UUID) ([]Bill, error) {
	q := dbqueries.New()
	rows, err := q.ListBillHeadsByProcurementID(ctx, r.dbtx, procurementID)
	if err != nil {
		return nil, err
	}
	out := make([]Bill, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapBill(row))
	}
	return out, nil
}

func (r *repoImpl) ListBillVersionsByLineageID(ctx context.Context, lineageID uuid.UUID) ([]Bill, error) {
	q := dbqueries.New()
	rows, err := q.ListBillVersionsByLineageID(ctx, r.dbtx, lineageID)
	if err != nil {
		return nil, err
	}
	out := make([]Bill, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapBill(row))
	}
	return out, nil
}

func (r *repoImpl) ListBillsByProcurementID(ctx context.Context, procurementID uuid.UUID) ([]Bill, error) {
	q := dbqueries.New()
	rows, err := q.ListBillsByProcurementID(ctx, r.dbtx, procurementID)
	if err != nil {
		return nil, err
	}
	out := make([]Bill, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapBill(row))
	}
	return out, nil
}

func (r *repoImpl) ListBills(ctx context.Context, limit, offset int32) ([]Bill, error) {
	q := dbqueries.New()
	rows, err := q.ListBills(ctx, r.dbtx, &dbqueries.ListBillsParams{Limit: limit, Offset: offset})
	if err != nil {
		return nil, err
	}
	out := make([]Bill, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapBill(row))
	}
	return out, nil
}

func (r *repoImpl) UpdateBillStatus(ctx context.Context, id uuid.UUID, status, fromStatus string, reason *string, now time.Time) (*Bill, error) {
	q := dbqueries.New()
	row, err := q.UpdateBillStatus(ctx, r.dbtx, &dbqueries.UpdateBillStatusParams{
		ID:              id,
		Status:          status,
		RejectionReason: textPtr(reason),
		UpdatedAt:       timeVal(now),
		FromStatus:      fromStatus,
	})
	if err != nil {
		return nil, err
	}
	return mapBill(row), nil
}

func (r *repoImpl) UpdateBillAmount(ctx context.Context, id uuid.UUID, amountCents *int64, now time.Time) (*Bill, error) {
	q := dbqueries.New()
	row, err := q.UpdateBillAmount(ctx, r.dbtx, &dbqueries.UpdateBillAmountParams{
		ID:          id,
		AmountCents: int8Ptr(amountCents),
		UpdatedAt:   timeVal(now),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapBill(row), nil
}

func (r *repoImpl) DeleteBill(ctx context.Context, id uuid.UUID) (int64, error) {
	q := dbqueries.New()
	return q.DeleteBill(ctx, r.dbtx, id)
}

func (r *repoImpl) DeleteBillTimelineByLineageID(ctx context.Context, lineageID uuid.UUID) (int64, error) {
	q := dbqueries.New()
	return q.DeleteBillTimelineByLineageID(ctx, r.dbtx, lineageID)
}

func (r *repoImpl) DeleteBillsByLineageID(ctx context.Context, lineageID uuid.UUID) (int64, error) {
	q := dbqueries.New()
	return q.DeleteBillsByLineageID(ctx, r.dbtx, lineageID)
}

func (r *repoImpl) ListBillTimelineByLineageID(ctx context.Context, lineageID uuid.UUID) ([]BillTimelineEvent, error) {
	q := dbqueries.New()
	rows, err := q.ListBillTimelineByLineageID(ctx, r.dbtx, lineageID)
	if err != nil {
		return nil, err
	}
	out := make([]BillTimelineEvent, 0, len(rows))
	for _, row := range rows {
		out = append(out, BillTimelineEvent{
			ID:          row.ID,
			BillID:      row.BillID,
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

func mapProcurement(row *dbqueries.Procurement) *Procurement {
	return &Procurement{
		ID:                row.ID,
		OrgID:             row.OrgID,
		VerticalOrgID:     row.VerticalOrgID,
		VenueID:           fromPgUUID(row.VenueID),
		EventID:           fromPgUUID(row.EventID),
		Title:             row.Title,
		Description:       row.Description,
		AmountCents:       fromPgInt8(row.AmountCents),
		DispatchedCents:   fromPgInt8(row.DispatchedCents),
		DispatchedAt:      fromPgTimePtr(row.DispatchedAt),
		Status:            row.Status,
		RequestedByUserID: row.RequestedByUserID,
		RejectionReason:   fromPgText(row.RejectionReason),
		CreatedAt:         fromPgTime(row.CreatedAt),
		UpdatedAt:         fromPgTime(row.UpdatedAt),
	}
}

func mapBill(row *dbqueries.Bill) *Bill {
	return &Bill{
		ID:               row.ID,
		LineageID:        row.LineageID,
		Version:          int(row.Version),
		ProcurementID:    row.ProcurementID,
		OrgID:            row.OrgID,
		VerticalOrgID:    row.VerticalOrgID,
		FileName:         row.FileName,
		FileType:         row.FileType,
		StorageKey:       row.StorageKey,
		SizeBytes:        fromPgInt8(row.SizeBytes),
		AmountCents:      fromPgInt8(row.AmountCents),
		Status:           row.Status,
		UploadedByUserID: row.UploadedByUserID,
		RejectionReason:  fromPgText(row.RejectionReason),
		CreatedAt:        fromPgTime(row.CreatedAt),
		UpdatedAt:        fromPgTime(row.UpdatedAt),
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

func timeVal(t time.Time) pgtype.Timestamp {
	return pgtype.Timestamp{Time: t.UTC(), Valid: true}
}

func timePtr(t time.Time) pgtype.Timestamp {
	return pgtype.Timestamp{Time: t.UTC(), Valid: true}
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

func int8Ptr(n *int64) pgtype.Int8 {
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
