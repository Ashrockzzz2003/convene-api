package db

import (
	"context"
	"fmt"

	"github.com/IAmRiteshKoushik/convene-platform/internal/config"
	dbgen "github.com/IAmRiteshKoushik/convene-platform/internal/db/gen"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DBClient struct {
	OLTPPool *pgxpool.Pool
	OLAPPool *pgxpool.Pool

	TxQueries        *dbgen.Queries
	AnalyticsQueries *dbgen.Queries
}

func New(ctx context.Context, cfg config.DatabaseConfig) (*DBClient, error) {
	oltpConfig, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse OLTP configuration %w", err)
	}
	oltpConfig.MaxConns = int32(cfg.PoolMaxConns)

	oltpPool, err := pgxpool.NewWithConfig(ctx, oltpConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize OLTP connection pool: %w", err)
	}

	return &DBClient{
		OLTPPool:  oltpPool,
		TxQueries: dbgen.New(),
	}, nil
}

func (db *DBClient) Close() {
	db.OLTPPool.Close()
	db.OLAPPool.Close()
}
