package db

import "context"

type OLAPChecker struct {
	client *DBClient
}

func NewOLAPChecker(c *DBClient) *OLAPChecker {
	return &OLAPChecker{client: c}
}

// TODO: To be implemented. Replace this with a minimal query to make sure
// pg_duckdb extension is loaded and functional in the runtime
func (c *OLAPChecker) CheckStatus(ctx context.Context) (bool, error) {
	return true, nil
}
