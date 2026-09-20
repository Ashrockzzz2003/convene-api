package venuerepo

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
	return &repoImpl{
		dbtx: dbtx,
		log:  log.Named(literals.RepoVenue),
	}
}

func (r *repoImpl) GetOrganizationByID(ctx context.Context, orgID uuid.UUID) (*Org, error) {
	q := dbqueries.New()
	row, err := q.GetOrganizationByID(ctx, r.dbtx, orgID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &Org{ID: row.ID, Slug: row.Slug}, nil
}

func (r *repoImpl) InsertVenue(ctx context.Context, p CreateVenueParams) (*Venue, error) {
	q := dbqueries.New()
	row, err := q.InsertVenue(ctx, r.dbtx, &dbqueries.InsertVenueParams{
		ID:          p.ID,
		OrgID:       p.OrgID,
		Name:        p.Name,
		Description: textPtr(p.Description),
		Meta:        metaBytes(p.Meta),
		IsHidden:    p.IsHidden,
		CreatedAt:   textutils.ToPgtime(p.CreatedAt),
	})
	if err != nil {
		return nil, err
	}
	return mapVenue(row), nil
}

func (r *repoImpl) GetVenueByID(ctx context.Context, id uuid.UUID) (*Venue, error) {
	q := dbqueries.New()
	row, err := q.GetVenueByID(ctx, r.dbtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapVenue(row), nil
}

func (r *repoImpl) ListVenuesByOrgID(ctx context.Context, orgID uuid.UUID, includeHidden bool) ([]Venue, error) {
	q := dbqueries.New()
	rows, err := q.ListVenuesByOrgID(ctx, r.dbtx, &dbqueries.ListVenuesByOrgIDParams{
		OrgID:         orgID,
		IncludeHidden: includeHidden,
	})
	if err != nil {
		return nil, err
	}
	out := make([]Venue, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapVenue(row))
	}
	return out, nil
}

func (r *repoImpl) ListAllVenues(ctx context.Context, includeHidden bool) ([]Venue, error) {
	q := dbqueries.New()
	rows, err := q.ListAllVenues(ctx, r.dbtx, includeHidden)
	if err != nil {
		return nil, err
	}
	out := make([]Venue, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapVenue(row))
	}
	return out, nil
}

func (r *repoImpl) UpdateVenue(ctx context.Context, p UpdateVenueParams) (*Venue, error) {
	q := dbqueries.New()
	row, err := q.UpdateVenue(ctx, r.dbtx, &dbqueries.UpdateVenueParams{
		ID:          p.ID,
		Name:        p.Name,
		Description: textPtr(p.Description),
		Meta:        metaBytes(p.Meta),
		IsHidden:    p.IsHidden,
		UpdatedAt:   textutils.ToPgtime(p.UpdatedAt),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapVenue(row), nil
}

func (r *repoImpl) SoftHideVenue(ctx context.Context, id uuid.UUID, updatedAt time.Time) (*Venue, error) {
	q := dbqueries.New()
	row, err := q.SoftHideVenue(ctx, r.dbtx, &dbqueries.SoftHideVenueParams{
		ID:        id,
		UpdatedAt: textutils.ToPgtime(updatedAt),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapVenue(row), nil
}

func mapVenue(row *dbqueries.Venue) *Venue {
	if row == nil {
		return nil
	}
	return &Venue{
		ID:          row.ID,
		OrgID:       row.OrgID,
		Name:        row.Name,
		Description: textFromPg(row.Description),
		Meta:        json.RawMessage(row.Meta),
		IsHidden:    row.IsHidden,
		CreatedAt:   fromPgtime(row.CreatedAt),
		UpdatedAt:   fromPgtime(row.UpdatedAt),
	}
}

func textPtr(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func textFromPg(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	s := t.String
	return &s
}

func metaBytes(m json.RawMessage) []byte {
	if len(m) == 0 {
		return nil
	}
	return []byte(m)
}

func fromPgtime(t pgtype.Timestamp) time.Time {
	if !t.Valid {
		return time.Time{}
	}
	return t.Time
}
