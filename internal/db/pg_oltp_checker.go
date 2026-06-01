package db

import (
	"context"
	"fmt"
	"time"
)

type OLTPChecker struct {
	client *DBClient
}

func NewOLTPChecker(c *DBClient) *OLTPChecker {
	return &OLTPChecker{client: c}
}

func (c *OLTPChecker) CheckStatus(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := c.client.OLTPPool.Ping(ctx); err != nil {
		return false, fmt.Errorf("oltp pool unhealthy: %w", err)
	}
	return true, nil
}
