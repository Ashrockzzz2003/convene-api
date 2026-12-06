package appreleaserepo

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
	return &repoImpl{dbtx: dbtx, log: log.Named(literals.RepoAppRelease)}
}

func (r *repoImpl) GetByPlatform(ctx context.Context, platform string) (*AppRelease, error) {
	q := dbqueries.New()
	row, err := q.GetAppReleaseByPlatform(ctx, r.dbtx, platform)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapRow(row), nil
}

func (r *repoImpl) Upsert(ctx context.Context, p UpsertParams) (*AppRelease, error) {
	q := dbqueries.New()
	row, err := q.UpsertAppRelease(ctx, r.dbtx, &dbqueries.UpsertAppReleaseParams{
		Platform:                p.Platform,
		LatestVersionCode:       p.LatestVersionCode,
		LatestVersionName:       p.LatestVersionName,
		MinSupportedVersionCode: p.MinSupportedVersionCode,
		DownloadUrl:             p.DownloadURL,
		Message:                 textPtr(p.Message),
		UpdatedAt:               textutils.ToPgtime(p.UpdatedAt),
	})
	if err != nil {
		return nil, err
	}
	return mapRow(row), nil
}

func mapRow(row *dbqueries.AppRelease) *AppRelease {
	if row == nil {
		return nil
	}
	return &AppRelease{
		Platform:                row.Platform,
		LatestVersionCode:       row.LatestVersionCode,
		LatestVersionName:       row.LatestVersionName,
		MinSupportedVersionCode: row.MinSupportedVersionCode,
		DownloadURL:             row.DownloadUrl,
		Message:                 fromPgText(row.Message),
		UpdatedAt:               fromPgTimeVal(row.UpdatedAt),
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

func fromPgTimeVal(t pgtype.Timestamp) time.Time {
	if !t.Valid {
		return time.Time{}
	}
	return t.Time
}
