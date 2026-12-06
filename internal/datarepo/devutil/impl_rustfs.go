package devutil

import (
	"context"
	"errors"
	"io"

	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/rustfs"
)

func (r *repoImpl) PresignRustFSPut(ctx context.Context, objectKey, contentType string) (rustfs.PresignedPut, error) {
	if r.rustfs == nil {
		return rustfs.PresignedPut{}, errors.New("rustfs is not enabled")
	}
	return r.rustfs.PresignPut(ctx, objectKey, contentType)
}

func (r *repoImpl) UploadRustFSWithPresignedPut(ctx context.Context, objectKey, contentType string, body io.Reader) (rustfs.PresignedPut, error) {
	if r.rustfs == nil {
		return rustfs.PresignedPut{}, errors.New("rustfs is not enabled")
	}
	return r.rustfs.UploadWithPresignedPut(ctx, objectKey, contentType, body)
}
