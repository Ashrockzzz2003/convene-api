package statusrepo

import "context"

type DataRepo interface {
	PingDb(ctx context.Context) (bool, error)
	PingKv(ctx context.Context) (bool, error)
}
