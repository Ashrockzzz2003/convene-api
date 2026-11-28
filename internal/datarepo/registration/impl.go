package registrationrepo

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type repoImpl struct {
	dbtx dbqueries.DBTX
	log  *logger.Logger
}

func NewRepo(dbtx dbqueries.DBTX, log *logger.Logger) DataRepo {
	return &repoImpl{dbtx: dbtx, log: log.Named(literals.RepoRegistration)}
}

func (r *repoImpl) List(ctx context.Context, q, status string, matchPapers bool) ([]Registration, error) {
	rows, err := dbqueries.New().ListConferenceRegistrations(ctx, r.dbtx, &dbqueries.ListConferenceRegistrationsParams{
		Status:      optionalText(status),
		Q:           optionalText(q),
		MatchPapers: matchPapers,
	})
	if err != nil {
		return nil, err
	}
	out := make([]Registration, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		ids := row.RegistrationTransactionIds
		if ids == nil {
			ids = []string{}
		}
		papers, err := decodePapers(row.Papers)
		if err != nil {
			return nil, err
		}
		out = append(out, Registration{
			EmailNormalized:            row.EmailNormalized,
			Name:                       row.Name,
			Phone:                      fromPgText(row.Phone),
			Affiliation:                row.Affiliation,
			Category:                   row.Category,
			Status:                     row.Status,
			RegistrationTransactionIDs: ids,
			Papers:                     papers,
			ArrivalDate:                fromPgDate(row.ArrivalDate),
			DepartureDate:              fromPgDate(row.DepartureDate),
			NeedsAccommodation:         row.NeedsAccommodation,
			SyncedAt:                   fromPgTime(row.SyncedAt),
		})
	}
	return out, nil
}

func (r *repoImpl) GetRevenue(ctx context.Context) (*RevenueSnapshot, error) {
	row, err := dbqueries.New().GetConferenceRevenue(ctx, r.dbtx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if row == nil {
		return nil, nil
	}
	return &RevenueSnapshot{
		Payload:  append([]byte(nil), row.Payload...),
		SyncedAt: fromPgTime(row.SyncedAt),
	}, nil
}

func (r *repoImpl) ReplaceSnapshot(ctx context.Context, rows []Registration, payload []byte, syncedAt time.Time) error {
	q := dbqueries.New()
	if err := q.DeleteConferenceRegistrations(ctx, r.dbtx); err != nil {
		return err
	}
	synced := textutils.ToPgtime(syncedAt)
	for _, row := range rows {
		ids := row.RegistrationTransactionIDs
		if ids == nil {
			ids = []string{}
		}
		papers, err := encodePapers(row.Papers)
		if err != nil {
			return err
		}
		if err := q.InsertConferenceRegistration(ctx, r.dbtx, &dbqueries.InsertConferenceRegistrationParams{
			EmailNormalized:            row.EmailNormalized,
			Name:                       row.Name,
			Phone:                      optionalTextPtr(row.Phone),
			Affiliation:                row.Affiliation,
			Category:                   row.Category,
			Status:                     row.Status,
			RegistrationTransactionIds: ids,
			Papers:                     papers,
			ArrivalDate:                toPgDate(row.ArrivalDate),
			DepartureDate:              toPgDate(row.DepartureDate),
			NeedsAccommodation:         row.NeedsAccommodation,
			SyncedAt:                   synced,
		}); err != nil {
			return err
		}
	}
	return q.UpsertConferenceRevenue(ctx, r.dbtx, &dbqueries.UpsertConferenceRevenueParams{
		Payload:  payload,
		SyncedAt: synced,
	})
}

func encodePapers(papers []Paper) (json.RawMessage, error) {
	if papers == nil {
		papers = []Paper{}
	}
	return json.Marshal(papers)
}

func decodePapers(raw json.RawMessage) ([]Paper, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return []Paper{}, nil
	}
	var papers []Paper
	if err := json.Unmarshal(raw, &papers); err != nil {
		return nil, err
	}
	if papers == nil {
		return []Paper{}, nil
	}
	return papers, nil
}

func optionalText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

func optionalTextPtr(s *string) pgtype.Text {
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

func fromPgTime(t pgtype.Timestamp) time.Time {
	if !t.Valid {
		return time.Time{}
	}
	return t.Time
}

func fromPgDate(d pgtype.Date) *time.Time {
	if !d.Valid {
		return nil
	}
	t := time.Date(d.Time.Year(), d.Time.Month(), d.Time.Day(), 0, 0, 0, 0, time.UTC)
	return &t
}

func toPgDate(t *time.Time) pgtype.Date {
	if t == nil || t.IsZero() {
		return pgtype.Date{}
	}
	return pgtype.Date{
		Time:             time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC),
		Valid:            true,
		InfinityModifier: pgtype.Finite,
	}
}
