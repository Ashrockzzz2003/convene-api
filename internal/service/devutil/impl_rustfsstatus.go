package devutil

import "context"

func (s *impl) GetRustFSStatus(ctx context.Context) (bool, error) {
	return s.store.GetStatusRepo().PingRustFS(ctx)
}
