package devutil

import (
	"context"
	"io"

	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/amqp"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/rustfs"
)

type DataRepo interface {
	PingDb(ctx context.Context) (bool, error)
	PingKv(ctx context.Context) (bool, error)
	PingAMQP(ctx context.Context) (bool, error)
	PingRustFS(ctx context.Context) (bool, error)
	PublishNotification(message amqp.Message) bool
	PresignRustFSPut(ctx context.Context, objectKey, contentType string) (rustfs.PresignedPut, error)
	UploadRustFSWithPresignedPut(ctx context.Context, objectKey, contentType string, body io.Reader) (rustfs.PresignedPut, error)
}
