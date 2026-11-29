package aiactionrepo

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *repoImpl) InsertUpload(ctx context.Context, upload Upload) (*Upload, error) {
	row, err := dbqueries.New().InsertAgentUpload(ctx, r.dbtx, &dbqueries.InsertAgentUploadParams{
		ID:           upload.ID,
		UploadedBy:   upload.UploadedBy,
		ThreadID:     upload.ThreadID,
		OriginalName: upload.OriginalName,
		ContentType:  upload.ContentType,
		StorageKey:   upload.StorageKey,
		SizeBytes:    upload.SizeBytes,
		CreatedAt:    textutils.ToPgtime(upload.CreatedAt),
	})
	if err != nil {
		return nil, err
	}
	return mapUpload(row), nil
}

func (r *repoImpl) UpdateUploadObject(ctx context.Context, id uuid.UUID, contentType string, sizeBytes int64, createdAt time.Time) (*Upload, error) {
	row, err := dbqueries.New().UpdateAgentUploadObject(ctx, r.dbtx, &dbqueries.UpdateAgentUploadObjectParams{
		ID:          id,
		ContentType: contentType,
		SizeBytes:   sizeBytes,
		CreatedAt:   textutils.ToPgtime(createdAt),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapUpload(row), nil
}

func (r *repoImpl) GetUploadByID(ctx context.Context, id uuid.UUID) (*Upload, error) {
	row, err := dbqueries.New().GetAgentUploadByID(ctx, r.dbtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapUpload(row), nil
}

func (r *repoImpl) GetUploadByUploaderThreadName(ctx context.Context, uploadedBy uuid.UUID, threadID, originalName string) (*Upload, error) {
	row, err := dbqueries.New().GetAgentUploadByUploaderThreadName(ctx, r.dbtx, &dbqueries.GetAgentUploadByUploaderThreadNameParams{
		UploadedBy:   uploadedBy,
		ThreadID:     threadID,
		OriginalName: originalName,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapUpload(row), nil
}

func (r *repoImpl) ListUploadsByUploaderAndThread(ctx context.Context, uploadedBy uuid.UUID, threadID string) ([]Upload, error) {
	rows, err := dbqueries.New().ListAgentUploadsByUploaderAndThread(ctx, r.dbtx, &dbqueries.ListAgentUploadsByUploaderAndThreadParams{
		UploadedBy: uploadedBy,
		ThreadID:   threadID,
	})
	if err != nil {
		return nil, err
	}
	out := make([]Upload, 0, len(rows))
	for _, row := range rows {
		if mapped := mapUpload(row); mapped != nil {
			out = append(out, *mapped)
		}
	}
	return out, nil
}

func (r *repoImpl) UploadObject(ctx context.Context, objectKey, contentType string, body io.Reader) error {
	if r.rustfs == nil {
		return fmt.Errorf("object storage is not configured")
	}
	_, err := r.rustfs.UploadWithPresignedPut(ctx, objectKey, contentType, body)
	return err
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

func mapUpload(row *dbqueries.AgentUpload) *Upload {
	if row == nil {
		return nil
	}
	return &Upload{
		ID:           row.ID,
		UploadedBy:   row.UploadedBy,
		ThreadID:     row.ThreadID,
		OriginalName: row.OriginalName,
		ContentType:  row.ContentType,
		StorageKey:   row.StorageKey,
		SizeBytes:    row.SizeBytes,
		CreatedAt:    fromPgTime(row.CreatedAt),
	}
}
