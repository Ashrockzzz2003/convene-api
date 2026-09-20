package event

import (
	"context"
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
	return &repoImpl{dbtx: dbtx, log: log.Named(literals.Namespace("datarepo.event"))}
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

func (r *repoImpl) InsertEvent(ctx context.Context, p InsertEventParams) (*Event, error) {
	q := dbqueries.New()
	row, err := q.InsertEvent(ctx, r.dbtx, &dbqueries.InsertEventParams{
		ID:          p.ID,
		OrgID:       p.OrgID,
		VenueID:     p.VenueID,
		Name:        p.Name,
		Description: p.Description,
		StartAt:     textutils.ToPgtime(p.StartAt),
		EndAt:       textutils.ToPgtime(p.EndAt),
		PosterUrl:   textPtr(p.PosterURL),
		CreatedAt:   textutils.ToPgtime(p.CreatedAt),
	})
	if err != nil {
		return nil, err
	}
	return mapEvent(row), nil
}

func (r *repoImpl) GetEventByID(ctx context.Context, id uuid.UUID) (*Event, error) {
	q := dbqueries.New()
	row, err := q.GetEventByID(ctx, r.dbtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapEvent(row), nil
}

func (r *repoImpl) ListEventsByOrgID(ctx context.Context, orgID uuid.UUID, venueID *uuid.UUID) ([]EventListRow, error) {
	q := dbqueries.New()
	rows, err := q.ListEventsByOrgID(ctx, r.dbtx, &dbqueries.ListEventsByOrgIDParams{
		OrgID:   orgID,
		VenueID: uuidPtr(venueID),
	})
	if err != nil {
		return nil, err
	}
	out := make([]EventListRow, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapEventListRowFromOrg(row))
	}
	return out, nil
}

func (r *repoImpl) ListEventsByVenueID(ctx context.Context, venueID uuid.UUID) ([]EventListRow, error) {
	q := dbqueries.New()
	rows, err := q.ListEventsByVenueID(ctx, r.dbtx, venueID)
	if err != nil {
		return nil, err
	}
	out := make([]EventListRow, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapEventListRowFromVenue(row))
	}
	return out, nil
}

func (r *repoImpl) UpdateEvent(ctx context.Context, p UpdateEventParams) (*Event, error) {
	q := dbqueries.New()
	row, err := q.UpdateEvent(ctx, r.dbtx, &dbqueries.UpdateEventParams{
		ID:          p.ID,
		VenueID:     p.VenueID,
		Name:        p.Name,
		Description: p.Description,
		StartAt:     textutils.ToPgtime(p.StartAt),
		EndAt:       textutils.ToPgtime(p.EndAt),
		PosterUrl:   textPtr(p.PosterURL),
		UpdatedAt:   textutils.ToPgtime(p.UpdatedAt),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapEvent(row), nil
}

func (r *repoImpl) DeleteEvent(ctx context.Context, id uuid.UUID) error {
	q := dbqueries.New()
	return q.DeleteEvent(ctx, r.dbtx, id)
}

func (r *repoImpl) CountEventEntriesByEventID(ctx context.Context, eventID uuid.UUID) (int64, error) {
	q := dbqueries.New()
	return q.CountEventEntriesByEventID(ctx, r.dbtx, eventID)
}

func (r *repoImpl) CountEventSpeakersByEventID(ctx context.Context, eventID uuid.UUID) (int64, error) {
	q := dbqueries.New()
	return q.CountEventSpeakersByEventID(ctx, r.dbtx, eventID)
}

func (r *repoImpl) InsertSpeaker(ctx context.Context, p InsertSpeakerParams) (*Speaker, error) {
	q := dbqueries.New()
	row, err := q.InsertEventSpeaker(ctx, r.dbtx, &dbqueries.InsertEventSpeakerParams{
		ID:        p.ID,
		EventID:   p.EventID,
		UserID:    p.UserID,
		Name:      p.Name,
		Email:     p.Email,
		Title:     textPtr(p.Title),
		CreatedAt: textutils.ToPgtime(p.CreatedAt),
	})
	if err != nil {
		return nil, err
	}
	return mapSpeaker(row), nil
}

func (r *repoImpl) GetSpeakerByID(ctx context.Context, id uuid.UUID) (*Speaker, error) {
	q := dbqueries.New()
	row, err := q.GetEventSpeakerByID(ctx, r.dbtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapSpeaker(row), nil
}

func (r *repoImpl) ListSpeakersByEventID(ctx context.Context, eventID uuid.UUID) ([]Speaker, error) {
	q := dbqueries.New()
	rows, err := q.ListEventSpeakersByEventID(ctx, r.dbtx, eventID)
	if err != nil {
		return nil, err
	}
	out := make([]Speaker, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapSpeaker(row))
	}
	return out, nil
}

func (r *repoImpl) UpdateSpeaker(ctx context.Context, p UpdateSpeakerParams) (*Speaker, error) {
	q := dbqueries.New()
	row, err := q.UpdateEventSpeaker(ctx, r.dbtx, &dbqueries.UpdateEventSpeakerParams{
		ID:        p.ID,
		UserID:    p.UserID,
		Name:      p.Name,
		Email:     p.Email,
		Title:     textPtr(p.Title),
		UpdatedAt: textutils.ToPgtime(p.UpdatedAt),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapSpeaker(row), nil
}

func (r *repoImpl) DeleteSpeaker(ctx context.Context, id uuid.UUID) error {
	q := dbqueries.New()
	return q.DeleteEventSpeaker(ctx, r.dbtx, id)
}

func (r *repoImpl) InsertRegistration(ctx context.Context, p InsertRegistrationParams) (*Registration, error) {
	q := dbqueries.New()
	row, err := q.InsertEventRegistration(ctx, r.dbtx, &dbqueries.InsertEventRegistrationParams{
		ID:           p.ID,
		EventID:      p.EventID,
		Name:         p.Name,
		Email:        p.Email,
		Organization: textPtr(p.Organization),
		CreatedAt:    textutils.ToPgtime(p.CreatedAt),
	})
	if err != nil {
		return nil, err
	}
	return mapRegistration(row), nil
}

func (r *repoImpl) GetRegistrationByID(ctx context.Context, id uuid.UUID) (*Registration, error) {
	q := dbqueries.New()
	row, err := q.GetEventRegistrationByID(ctx, r.dbtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapRegistration(row), nil
}

func (r *repoImpl) ListRegistrationsByEventID(ctx context.Context, eventID uuid.UUID) ([]Registration, error) {
	q := dbqueries.New()
	rows, err := q.ListEventRegistrationsByEventID(ctx, r.dbtx, eventID)
	if err != nil {
		return nil, err
	}
	out := make([]Registration, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapRegistration(row))
	}
	return out, nil
}

func (r *repoImpl) InsertEntry(ctx context.Context, p InsertEntryParams) (*Entry, error) {
	q := dbqueries.New()
	row, err := q.InsertEventEntry(ctx, r.dbtx, &dbqueries.InsertEventEntryParams{
		ID:             p.ID,
		EventID:        p.EventID,
		Kind:           p.Kind,
		RegistrationID: uuidPtr(p.RegistrationID),
		AttendeeName:   p.AttendeeName,
		Email:          textPtr(p.Email),
		Organization:   textPtr(p.Organization),
		GateNote:       textPtr(p.GateNote),
		EnteredBy:      p.EnteredBy,
		EnteredAt:      textutils.ToPgtime(p.EnteredAt),
	})
	if err != nil {
		return nil, err
	}
	return mapEntry(row), nil
}

func (r *repoImpl) GetEntryByID(ctx context.Context, id uuid.UUID) (*Entry, error) {
	q := dbqueries.New()
	row, err := q.GetEventEntryByID(ctx, r.dbtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapEntry(row), nil
}

func (r *repoImpl) ListEntriesByEventID(ctx context.Context, eventID uuid.UUID) ([]Entry, error) {
	q := dbqueries.New()
	rows, err := q.ListEventEntriesByEventID(ctx, r.dbtx, eventID)
	if err != nil {
		return nil, err
	}
	out := make([]Entry, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapEntry(row))
	}
	return out, nil
}

func (r *repoImpl) UpdateEntry(ctx context.Context, p UpdateEntryParams) (*Entry, error) {
	q := dbqueries.New()
	row, err := q.UpdateEventEntry(ctx, r.dbtx, &dbqueries.UpdateEventEntryParams{
		ID:           p.ID,
		AttendeeName: p.AttendeeName,
		Email:        textPtr(p.Email),
		Organization: textPtr(p.Organization),
		GateNote:     textPtr(p.GateNote),
		UpdatedAt:    textutils.ToPgtime(p.UpdatedAt),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapEntry(row), nil
}

func (r *repoImpl) DeleteEntry(ctx context.Context, id uuid.UUID) error {
	q := dbqueries.New()
	return q.DeleteEventEntry(ctx, r.dbtx, id)
}

func mapEvent(row *dbqueries.Event) *Event {
	if row == nil {
		return nil
	}
	return &Event{
		ID:          row.ID,
		OrgID:       row.OrgID,
		VenueID:     row.VenueID,
		Name:        row.Name,
		Description: row.Description,
		StartAt:     fromPgTime(row.StartAt),
		EndAt:       fromPgTime(row.EndAt),
		PosterURL:   fromPgText(row.PosterUrl),
		CreatedAt:   fromPgTime(row.CreatedAt),
		UpdatedAt:   fromPgTime(row.UpdatedAt),
	}
}

func mapEventListRowFromOrg(row *dbqueries.ListEventsByOrgIDRow) EventListRow {
	return EventListRow{
		ID:          row.ID,
		OrgID:       row.OrgID,
		VenueID:     row.VenueID,
		Name:        row.Name,
		Description: row.Description,
		StartAt:     fromPgTime(row.StartAt),
		EndAt:       fromPgTime(row.EndAt),
		PosterURL:   fromPgText(row.PosterUrl),
		CreatedAt:   fromPgTime(row.CreatedAt),
		UpdatedAt:   fromPgTime(row.UpdatedAt),
		VenueName:   row.VenueName,
	}
}

func mapEventListRowFromVenue(row *dbqueries.ListEventsByVenueIDRow) EventListRow {
	return EventListRow{
		ID:          row.ID,
		OrgID:       row.OrgID,
		VenueID:     row.VenueID,
		Name:        row.Name,
		Description: row.Description,
		StartAt:     fromPgTime(row.StartAt),
		EndAt:       fromPgTime(row.EndAt),
		PosterURL:   fromPgText(row.PosterUrl),
		CreatedAt:   fromPgTime(row.CreatedAt),
		UpdatedAt:   fromPgTime(row.UpdatedAt),
		VenueName:   row.VenueName,
	}
}

func mapSpeaker(row *dbqueries.EventSpeaker) *Speaker {
	if row == nil {
		return nil
	}
	return &Speaker{
		ID:        row.ID,
		EventID:   row.EventID,
		UserID:    row.UserID,
		Name:      row.Name,
		Email:     row.Email,
		Title:     fromPgText(row.Title),
		CreatedAt: fromPgTime(row.CreatedAt),
		UpdatedAt: fromPgTime(row.UpdatedAt),
	}
}

func mapRegistration(row *dbqueries.EventRegistration) *Registration {
	if row == nil {
		return nil
	}
	return &Registration{
		ID:           row.ID,
		EventID:      row.EventID,
		Name:         row.Name,
		Email:        row.Email,
		Organization: fromPgText(row.Organization),
		CreatedAt:    fromPgTime(row.CreatedAt),
	}
}

func mapEntry(row *dbqueries.EventEntry) *Entry {
	if row == nil {
		return nil
	}
	return &Entry{
		ID:             row.ID,
		EventID:        row.EventID,
		Kind:           row.Kind,
		RegistrationID: fromPgUUID(row.RegistrationID),
		AttendeeName:   row.AttendeeName,
		Email:          fromPgText(row.Email),
		Organization:   fromPgText(row.Organization),
		GateNote:       fromPgText(row.GateNote),
		EnteredBy:      row.EnteredBy,
		EnteredAt:      fromPgTime(row.EnteredAt),
		UpdatedAt:      fromPgTime(row.UpdatedAt),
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

func fromPgTime(t pgtype.Timestamp) time.Time {
	if !t.Valid {
		return time.Time{}
	}
	return t.Time
}
