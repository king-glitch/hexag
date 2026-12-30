package sql

import (
	"context"
	"io/fs"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
)

const migrationLockID = 7310579112046

// Migrate applies every *.up.sql file in the root of files that schema_migration does not list yet, in name order.
// Each file runs in its own transaction under an advisory lock, so concurrent deploys are safe.
//
// shortcut: a file cannot hold statements Postgres bans in a transaction (CREATE INDEX CONCURRENTLY),
// add a no-transaction marker when a project needs one.
func Migrate(ctx context.Context, pool *pgxpool.Pool, files fs.FS) error {
	names, err := fs.Glob(files, "*.up.sql")
	if err != nil {
		return errors.Wrap(err, "failed to list migrations")
	}

	runner := NewRunner(pool)
	for _, name := range names {
		script, err := fs.ReadFile(files, name)
		if err != nil {
			return errors.Wrapf(err, "failed to read migration %s", name)
		}

		if err := runner.Run(
			ctx,
			func(ctx context.Context) error {
				return applyMigration(ctx, Conn(ctx, pool), name, string(script))
			},
		); err != nil {
			return errors.Wrapf(err, "failed to apply migration %s", name)
		}
	}

	return nil
}

func applyMigration(ctx context.Context, tx DBTX, name string, script string) error {
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", int64(migrationLockID)); err != nil {
		return errors.Wrap(err, "failed to lock migrations")
	}

	if _, err := tx.Exec(
		ctx,
		"CREATE TABLE IF NOT EXISTS schema_migration (name text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())",
	); err != nil {
		return errors.Wrap(err, "failed to create schema_migration table")
	}

	tag, err := tx.Exec(ctx, "INSERT INTO schema_migration (name) VALUES ($1) ON CONFLICT DO NOTHING", name)
	if err != nil {
		return errors.Wrap(err, "failed to record migration")
	}
	if tag.RowsAffected() == 0 {
		return nil
	}

	if _, err := tx.Exec(ctx, script); err != nil {
		return errors.Wrap(err, "failed to run migration script")
	}

	return nil
}
