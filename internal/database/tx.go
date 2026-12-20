package database

import (
	"context"
	"database/sql"

	"github.com/uptrace/bun"
)

// RunInTx executes fn inside a PostgreSQL transaction, rolling back on error or panic.
func RunInTx(ctx context.Context, db *bun.DB, fn func(ctx context.Context, tx bun.Tx) error) error {
	return db.RunInTx(ctx, &sql.TxOptions{}, fn)
}
