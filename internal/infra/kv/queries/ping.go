package kvqueries

import (
	"context"

	"github.com/redis/go-redis/v9"
)

func (q *Queries) PingKv(ctx context.Context, rdb *redis.Client) (string, error) {
	cmd := rdb.Ping(ctx)

	if err := cmd.Err(); err != nil {
		return "", err
	}
	return cmd.Val(), nil
}
