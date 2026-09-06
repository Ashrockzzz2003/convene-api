package devutil

import "context"

type Service interface {
	GetDbStatus(ctx context.Context) (bool, error)
	GetKvStatus(ctx context.Context) (bool, error)
}
