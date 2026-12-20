package database

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/rs/zerolog"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"

	"discord-bot/migrations"
)

// NormalizeDSN cleans pooler-specific query params (pgbouncer, channel_binding)
// that pgdriver does not support, and ensures sslmode=require for managed hosts.
func NormalizeDSN(dsn string) string {
	u, err := url.Parse(strings.TrimSpace(dsn))
	if err != nil || u.Scheme == "" {
		return dsn
	}

	q := u.Query()
	q.Del("pgbouncer")
	q.Del("channel_binding")

	host := strings.ToLower(u.Hostname())
	if q.Get("sslmode") == "" && (strings.Contains(host, "supabase.") || strings.Contains(host, "neon.tech")) {
		q.Set("sslmode", "require")
	}

	u.RawQuery = q.Encode()
	return u.String()
}

// Connect opens a pooled PostgreSQL connection (Supabase/Neon-compatible) and verifies connectivity.
func Connect(ctx context.Context, dsn string, logger zerolog.Logger) (*bun.DB, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, fmt.Errorf("database DSN is empty")
	}

	cleanDSN := NormalizeDSN(dsn)
	sqldb := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(cleanDSN)))
	sqldb.SetMaxOpenConns(10)
	sqldb.SetMaxIdleConns(5)
	sqldb.SetConnMaxLifetime(30 * time.Minute)
	sqldb.SetConnMaxIdleTime(5 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := sqldb.PingContext(pingCtx); err != nil {
		_ = sqldb.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	db := bun.NewDB(sqldb, pgdialect.New())
	logger.Info().Msg("connected to PostgreSQL database")
	return db, nil
}

// RunMigrations applies embedded Goose SQL migrations to the connected database.
func RunMigrations(ctx context.Context, db *bun.DB, logger zerolog.Logger) error {
	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("set goose dialect: %w", err)
	}

	if err := goose.UpContext(ctx, db.DB, "."); err != nil {
		return fmt.Errorf("run goose migrations: %w", err)
	}

	logger.Info().Msg("database migrations up to date")
	return nil
}
