package registrationrepo

import (
	"context"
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

func (r *repoImpl) List(ctx context.Context, q, status string) ([]Registration, error) {
	rows, err := dbqueries.New().ListConferenceRegistrations(ctx, r.dbtx, &dbqueries.ListConferenceRegistrationsParams{
		Status: optionalText(status),
		Q:      optionalText(q),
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
		out = append(out, Registration{
			EmailNormalized:            row.EmailNormalized,
			Name:                       row.Name,
			Phone:                      fromPgText(row.Phone),
			Category:                   row.Category,
			Status:                     row.Status,
			RegistrationTransactionIDs: ids,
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
		if err := q.InsertConferenceRegistration(ctx, r.dbtx, &dbqueries.InsertConferenceRegistrationParams{
			EmailNormalized:            row.EmailNormalized,
			Name:                       row.Name,
			Phone:                      optionalTextPtr(row.Phone),
			Category:                   row.Category,
			Status:                     row.Status,
			RegistrationTransactionIds: ids,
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
