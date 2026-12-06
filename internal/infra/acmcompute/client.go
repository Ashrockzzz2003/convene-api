package acmcompute

import (
	"context"
	"sync"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Client is a read-only connection to the ACM Compute registration database.
type Client struct {
	pool *pgxpool.Pool
	log  *logger.Logger
}

func New(ctx context.Context, url string, log *logger.Logger) (*Client, error) {
	log = log.Named(literals.DBAcmCompute)
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = 2
	cfg.MinConns = 0
	cfg.MaxConnIdleTime = 30 * time.Second
	cfg.MaxConnLifetime = 30 * time.Minute
	cfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		if _, err := conn.Exec(ctx, "SET default_transaction_read_only = on"); err != nil {
			return err
		}
		_, err := conn.Exec(ctx, "SET statement_timeout = '15s'")
		return err
	}

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	pingCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, err
	}
	log.Info(ctx, "acm-compute read pool ready")
	return &Client{pool: pool, log: log}, nil
}

func (c *Client) Close() {
	if c == nil || c.pool == nil {
		return
	}
	c.pool.Close()
}

func (c *Client) ListMentees(ctx context.Context) ([]Mentee, error) {
	rows, err := c.pool.Query(ctx, listMenteesSQL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	raw, err := pgx.CollectRows(rows, pgx.RowToStructByName[menteeRow])
	if err != nil {
		return nil, err
	}
	return MapMentees(raw), nil
}

func (c *Client) ListAttendees(ctx context.Context) ([]Attendee, error) {
	rows, err := c.pool.Query(ctx, listAttendeesSQL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	raw, err := pgx.CollectRows(rows, pgx.RowToStructByName[attendeeRow])
	if err != nil {
		return nil, err
	}
	return GroupAttendees(raw), nil
}

// Revenue runs three ACM queries (by purpose, by category, receipts).
func (c *Client) Revenue(ctx context.Context) (Revenue, error) {
	purposeRows, err := c.pool.Query(ctx, revenueByPurposeSQL)
	if err != nil {
		return Revenue{}, err
	}
	defer purposeRows.Close()
	purposes, err := pgx.CollectRows(purposeRows, pgx.RowToStructByName[revenueRow])
	if err != nil {
		return Revenue{}, err
	}

	categoryRows, err := c.pool.Query(ctx, revenueByCategorySQL)
	if err != nil {
		return Revenue{}, err
	}
	defer categoryRows.Close()
	categories, err := pgx.CollectRows(categoryRows, pgx.RowToStructByName[categoryRevenueRow])
	if err != nil {
		return Revenue{}, err
	}

	receiptRows, err := c.pool.Query(ctx, revenueReceiptsSQL)
	if err != nil {
		return Revenue{}, err
	}
	defer receiptRows.Close()
	rawReceipts, err := pgx.CollectRows(receiptRows, pgx.RowToStructByName[receiptRow])
	if err != nil {
		return Revenue{}, err
	}

	out := SummarizeRevenue(purposes, categories)
	out.Receipts = MapReceipts(rawReceipts)
	return out, nil
}

var (
	globalMu sync.RWMutex
	global   *Client
)

func SetGlobal(c *Client) {
	globalMu.Lock()
	defer globalMu.Unlock()
	if global != nil {
		global.Close()
	}
	global = c
}

func Global() *Client {
	globalMu.RLock()
	defer globalMu.RUnlock()
	return global
}

func Configured() bool {
	return Global() != nil
}
