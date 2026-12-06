package devutil

import "context"

func (s *impl) GetDbStatus(ctx context.Context) (bool, error) {
	return s.store.GetStatusRepo().PingDb(ctx)
}
