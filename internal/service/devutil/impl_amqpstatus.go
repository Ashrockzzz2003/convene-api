package devutil

import "context"

func (s *impl) GetAMQPStatus(ctx context.Context) (bool, error) {
	return s.store.GetStatusRepo().PingAMQP(ctx)
}
