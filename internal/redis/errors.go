package redis

import "github.com/redis/go-redis/v9"

type Error string

const (
	ErrRedisNotEnabled Error = "redis: redis is not enabled"
	ErrRedisNil              = redis.Nil
)

func (e Error) Error() string {
	return string(e)
}

func (e Error) String() string {
	return e.Error()
}
