package registry

import "context"

type Checker interface {
	CheckStatus(ctx context.Context) (bool, error)
}
