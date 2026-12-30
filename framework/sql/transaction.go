package sql

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	hexports "github.com/king-glitch/hexag/framework/ports"
	"github.com/pkg/errors"
)

const rollbackTimeout = 5 * time.Second

// txKey includes the pool so a transaction on one database is never used for another.
type txKey struct {
	pool *pgxpool.Pool
}

// Conn returns the transaction Runner.Run put in ctx for this pool, or the pool itself.
func Conn(ctx context.Context, pool *pgxpool.Pool) DBTX {
	if tx, ok := ctx.Value(txKey{pool: pool}).(pgx.Tx); ok {
		return tx
	}

	return pool
}

type Runner struct {
	pool *pgxpool.Pool
}

func NewRunner(pool *pgxpool.Pool) hexports.TransactionRunnerAdapter {
	return Runner{pool: pool}
}

// Run commits when fn returns nil and rolls back on error or panic. A nested Run uses a savepoint.
func (r Runner) Run(ctx context.Context, fn func(ctx context.Context) error) error {
	key := txKey{pool: r.pool}

	begin := r.pool.Begin
	if outer, ok := ctx.Value(key).(pgx.Tx); ok {
		begin = outer.Begin
	}

	tx, err := begin(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}

	defer func() {
		// The request may already be canceled. After a commit this is a no-op, and if the rollback
		// itself fails pgx closes the connection, which makes Postgres roll back.
		rollbackCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), rollbackTimeout)
		defer cancel()
		_ = tx.Rollback(rollbackCtx)
	}()

	if err := fn(context.WithValue(ctx, key, tx)); err != nil {
		return errors.Wrap(err, "transaction callback failed")
	}

	if err := tx.Commit(ctx); err != nil {
		return errors.Wrap(err, "failed to commit transaction")
	}

	return nil
}
