package devutil

import (
	"context"

	devutilmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/devutil"
)

type Service interface {
	GetDbStatus(ctx context.Context) (bool, error)
	GetKvStatus(ctx context.Context) (bool, error)
	GetAMQPStatus(ctx context.Context) (bool, error)
	GetRustFSStatus(ctx context.Context) (bool, error)
	PublishNotification(ctx context.Context, req *devutilmodels.NotificationRequest) (devutilmodels.NotificationAcceptedResponse, error)
	GetRustFSPresignedPut(ctx context.Context, req devutilmodels.RustFSPresignedPutRequest) (devutilmodels.RustFSPresignedPutResponse, error)
	UploadRustFSWithPresignedPut(ctx context.Context, req devutilmodels.RustFSUploadProbeRequest) (devutilmodels.RustFSUploadProbeResponse, error)
}
