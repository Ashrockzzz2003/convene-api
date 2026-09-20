package transportrepo

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type repoImpl struct {
	dbtx dbqueries.DBTX
	log  *logger.Logger
}

func NewRepo(dbtx dbqueries.DBTX, log *logger.Logger) DataRepo {
	return &repoImpl{dbtx: dbtx, log: log.Named(literals.RepoTransport)}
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

func (r *repoImpl) InsertRequest(ctx context.Context, p InsertRequestParams) (*TransportRequest, error) {
	q := dbqueries.New()
	row, err := q.InsertTransportRequest(ctx, r.dbtx, &dbqueries.InsertTransportRequestParams{
		ID:                 p.ID,
		OrgID:              p.OrgID,
		Status:             p.Status,
		RequesterUserID:    uuidPtr(p.RequesterUserID),
		GuestName:          p.GuestName,
		GuestEmail:         p.GuestEmail,
		Notes:              textPtr(p.Notes),
		PickupLocation:     p.PickupLocation,
		PickupMapsUrl:      textPtr(p.PickupMapsURL),
		ExpectedAt:         textutils.ToPgtime(p.ExpectedAt),
		FleetRegistration:  pgtype.Text{},
		FleetDriverName:    pgtype.Text{},
		FleetDriverContact: pgtype.Text{},
		FleetCarModel:      pgtype.Text{},
		CancellationReason: pgtype.Text{},
		CreatedAt:          textutils.ToPgtime(p.CreatedAt),
	})
	if err != nil {
		return nil, err
	}
	return mapRequest(row), nil
}

func (r *repoImpl) GetRequestByID(ctx context.Context, id uuid.UUID) (*TransportRequest, error) {
	q := dbqueries.New()
	row, err := q.GetTransportRequestByID(ctx, r.dbtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapRequest(row), nil
}

func (r *repoImpl) ListRequestsByOrgID(ctx context.Context, orgID uuid.UUID, status *string) ([]TransportRequest, error) {
	q := dbqueries.New()
	rows, err := q.ListTransportRequestsByOrgID(ctx, r.dbtx, &dbqueries.ListTransportRequestsByOrgIDParams{
		OrgID:  orgID,
		Status: textPtr(status),
	})
	if err != nil {
		return nil, err
	}
	out := make([]TransportRequest, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapRequest(row))
	}
	return out, nil
}

func (r *repoImpl) GetActiveByRequester(ctx context.Context, userID uuid.UUID) (*TransportRequest, error) {
	q := dbqueries.New()
	row, err := q.GetActiveTransportRequestByRequester(ctx, r.dbtx, uuidPtr(&userID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapRequest(row), nil
}

func (r *repoImpl) UpdateRequest(ctx context.Context, p UpdateRequestParams) (*TransportRequest, error) {
	q := dbqueries.New()
	row, err := q.UpdateTransportRequest(ctx, r.dbtx, &dbqueries.UpdateTransportRequestParams{
		ID:                 p.ID,
		Status:             p.Status,
		FleetRegistration:  textPtr(p.FleetRegistration),
		FleetDriverName:    textPtr(p.FleetDriverName),
		FleetDriverContact: textPtr(p.FleetDriverContact),
		FleetCarModel:      textPtr(p.FleetCarModel),
		CancellationReason: textPtr(p.CancellationReason),
		UpdatedAt:          textutils.ToPgtime(p.UpdatedAt),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapRequest(row), nil
}

func (r *repoImpl) InsertNotification(ctx context.Context, p InsertNotificationParams) (*TransportNotification, error) {
	q := dbqueries.New()
	row, err := q.InsertTransportNotification(ctx, r.dbtx, &dbqueries.InsertTransportNotificationParams{
		ID:        p.ID,
		RequestID: p.RequestID,
		Audience:  p.Audience,
		Subject:   textPtr(p.Subject),
		Message:   p.Message,
		Extras:    metaBytes(p.Extras),
		SentBy:    p.SentBy,
		SentAt:    textutils.ToPgtime(p.SentAt),
	})
	if err != nil {
		return nil, err
	}
	return mapNotification(row), nil
}

func (r *repoImpl) ListNotificationsByRequestID(ctx context.Context, requestID uuid.UUID) ([]TransportNotification, error) {
	q := dbqueries.New()
	rows, err := q.ListTransportNotificationsByRequestID(ctx, r.dbtx, requestID)
	if err != nil {
		return nil, err
	}
	out := make([]TransportNotification, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapNotification(row))
	}
	return out, nil
}

func mapRequest(row *dbqueries.TransportRequest) *TransportRequest {
	if row == nil {
		return nil
	}
	return &TransportRequest{
		ID:                 row.ID,
		OrgID:              row.OrgID,
		Status:             row.Status,
		RequesterUserID:    fromPgUUID(row.RequesterUserID),
		GuestName:          row.GuestName,
		GuestEmail:         row.GuestEmail,
		Notes:              fromPgText(row.Notes),
		PickupLocation:     row.PickupLocation,
		PickupMapsURL:      fromPgText(row.PickupMapsUrl),
		ExpectedAt:         fromPgTimeVal(row.ExpectedAt),
		FleetRegistration:  fromPgText(row.FleetRegistration),
		FleetDriverName:    fromPgText(row.FleetDriverName),
		FleetDriverContact: fromPgText(row.FleetDriverContact),
		FleetCarModel:      fromPgText(row.FleetCarModel),
		CancellationReason: fromPgText(row.CancellationReason),
		CreatedAt:          fromPgTimeVal(row.CreatedAt),
		UpdatedAt:          fromPgTimeVal(row.UpdatedAt),
	}
}

func mapNotification(row *dbqueries.TransportNotification) *TransportNotification {
	return &TransportNotification{
		ID:        row.ID,
		RequestID: row.RequestID,
		Audience:  row.Audience,
		Subject:   fromPgText(row.Subject),
		Message:   row.Message,
		Extras:    json.RawMessage(row.Extras),
		SentBy:    row.SentBy,
		SentAt:    fromPgTimeVal(row.SentAt),
	}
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

func metaBytes(m json.RawMessage) []byte {
	if len(m) == 0 || string(m) == "null" {
		return nil
	}
	return []byte(m)
}

func fromPgTimeVal(t pgtype.Timestamp) time.Time {
	if !t.Valid {
		return time.Time{}
	}
	return t.Time
}
