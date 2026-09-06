package sessionutils

import (
	"context"
)

type SessionToken interface {
	GetSessionToken(ctx context.Context) (string, error)
	ValidateSessionToken(ctx context.Context, sessionKey, sessionType string) (string, string, error)
	DeleteSessionToken(ctx context.Context, sessionKey string) (string, error)
	GetSessionFromUserSession(ctx context.Context, sessionKey string) (string, error)
}
