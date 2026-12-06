package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/jackc/pgx/v5"
)

const (
	minPasswordRunes = 8
	maxPasswordRunes = 32
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "set-password: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	dsn := flag.String("dsn", "", "Postgres URL (DIRECT_DATABASE_URL)")
	email := flag.String("email", "", "account email")
	keepDemo := flag.Bool("keep-demo", false, "leave user.demo_password unchanged")
	dryRun := flag.Bool("dry-run", false, "print the match and exit without writing")
	flag.Parse()

	if strings.TrimSpace(*dsn) == "" {
		return errors.New("missing -dsn")
	}
	normalized := textutils.NormalizeEmail(*email)
	if normalized == "" {
		return errors.New("missing -email")
	}

	password := os.Getenv("PASSWORD")
	if !*dryRun {
		n := utf8.RuneCountInString(password)
		if n < minPasswordRunes || n > maxPasswordRunes {
			return fmt.Errorf("password must be %d–%d characters (login limit)", minPasswordRunes, maxPasswordRunes)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	conn, err := pgx.Connect(ctx, *dsn)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer conn.Close(ctx)

	var (
		id            string
		name          string
		storedEmail   string
		demoPassword  bool
		state         string
		hasIdentity   bool
	)
	err = conn.QueryRow(ctx, `
SELECT
  u.id::text,
  u.name,
  u.email_normalized,
  u.demo_password,
  u.state,
  (ai.user_id IS NOT NULL)
FROM "user" u
LEFT JOIN auth_identity ai
  ON ai.user_id = u.id
WHERE u.email_normalized = $1
`, normalized).Scan(&id, &name, &storedEmail, &demoPassword, &state, &hasIdentity)
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("no user with email %s", normalized)
	}
	if err != nil {
		return fmt.Errorf("lookup: %w", err)
	}
	if !hasIdentity {
		return fmt.Errorf("%s <%s> has no auth_identity row", name, storedEmail)
	}

	fmt.Printf("match: %s <%s> id=%s state=%s demo_password=%t\n", name, storedEmail, id, state, demoPassword)
	if *dryRun {
		fmt.Println("dry-run: no changes")
		return nil
	}

	hash, err := pkg.Hash(password)
	if err != nil {
		return fmt.Errorf("hash: %w", err)
	}

	tx, err := conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
UPDATE auth_identity
SET
  password_hash = $2,
  updated_at = now()
WHERE user_id = $1::uuid
`, id, hash)
	if err != nil {
		return fmt.Errorf("update password: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("update password: expected 1 row, got %d", tag.RowsAffected())
	}

	if !*keepDemo {
		if _, err := tx.Exec(ctx, `
UPDATE "user"
SET
  demo_password = false,
  updated_at = now()
WHERE id = $1::uuid
`, id); err != nil {
			return fmt.Errorf("clear demo_password: %w", err)
		}
		demoPassword = false
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	fmt.Printf("updated %s <%s> demo_password=%t\n", name, storedEmail, demoPassword)
	return nil
}
