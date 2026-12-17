package sql

import (
	"context"

	hexports "github.com/king-glitch/hexag/framework/ports"
	"github.com/pkg/errors"
	"github.com/skudra-go/ant"
)

type txController interface {
	Commit() error
	Rollback() error
}

type Runner[DB any] struct {
	db *DB
}

func NewRunner[DB any](db *DB) hexports.TransactionRunnerAdapter {
	return Runner[DB]{db: db}
}

func (r Runner[DB]) Run(
	ctx context.Context,
	fn func(ctx context.Context) error,
) (retErr error) {
	tx, err := ant.Begin[DB](ctx, r.db)
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}

	txHandle := any(tx).(ant.Handle)
	txCtrl := any(tx).(txController)
	committed := false

	defer func() {
		if !committed {
			if rbErr := txCtrl.Rollback(); rbErr != nil && retErr == nil {
				retErr = errors.Wrap(rbErr, "failed to rollback transaction")
			}
		}
	}()

	if err := fn(ant.InTx(ctx, txHandle)); err != nil {
		return errors.Wrap(err, "transaction callback failed")
	}

	if err := txCtrl.Commit(); err != nil {
		return errors.Wrap(err, "failed to commit transaction")
	}

	committed = true
	return nil
}
