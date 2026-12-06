package devutil

import "context"

func (s *impl) GetKvStatus(ctx context.Context) (bool, error) {
	return s.store.GetStatusRepo().PingKv(ctx)
}
