package sql

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/skudra-go/ant"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type integrationItem struct {
	ant.Base
	Name string
}

type integrationDB struct {
	ant.Context
	Items ant.Table[integrationItem]
}

var integrationItems = ant.Fields[integrationItem]()

func openIntegrationDB(t *testing.T) *integrationDB {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}

	ctx := t.Context()
	db, err := OpenPostgres[integrationDB](ctx, dsn)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = db.Close()
	})

	require.NoError(t, db.EnsureCreated(ctx))
	t.Cleanup(func() {
		_ = db.EnsureDeleted(context.Background())
	})

	return db
}

func TestPostgresIntegration_RunnerAndMapNotFound(t *testing.T) {
	db := openIntegrationDB(t)
	ctx := t.Context()
	runner := NewRunner(db)
	notFound := errors.New("item not found")

	// Missing row maps ant.ErrNotFound to caller sentinel
	_, err := db.Items.NoTracking().Where(ant.Eq(&integrationItems.Name, "missing")).First(ctx)
	require.Error(t, err)
	assert.ErrorIs(t, MapNotFound(err, notFound), notFound)

	// Commit persists writes made through ant.InTx context
	err = runner.Run(
		ctx,
		func(txCtx context.Context) error {
			return db.Items.Insert(txCtx, &integrationItem{Name: "committed"})
		},
	)
	require.NoError(t, err)

	found, err := db.Items.NoTracking().Where(ant.Eq(&integrationItems.Name, "committed")).First(ctx)
	require.NoError(t, err)
	assert.Equal(t, "committed", found.Name)

	// Callback error rolls back writes
	cbErr := errors.New("abort tx")
	err = runner.Run(
		ctx,
		func(txCtx context.Context) error {
			if err := db.Items.Insert(txCtx, &integrationItem{Name: "rolled_back"}); err != nil {
				return err
			}
			return cbErr
		},
	)
	require.ErrorIs(t, err, cbErr)

	_, err = db.Items.NoTracking().Where(ant.Eq(&integrationItems.Name, "rolled_back")).First(ctx)
	assert.ErrorIs(t, err, ant.ErrNotFound)

	// Panic rolls back writes
	assert.Panics(
		t,
		func() {
			_ = runner.Run(
				ctx,
				func(txCtx context.Context) error {
					if err := db.Items.Insert(txCtx, &integrationItem{Name: "panicked"}); err != nil {
						return err
					}
					panic("boom")
				},
			)
		},
	)

	_, err = db.Items.NoTracking().Where(ant.Eq(&integrationItems.Name, "panicked")).First(ctx)
	assert.ErrorIs(t, err, ant.ErrNotFound)

	// Nested Run uses savepoint: inner error rolls back only inner work
	err = runner.Run(
		ctx,
		func(outerCtx context.Context) error {
			if err := db.Items.Insert(outerCtx, &integrationItem{Name: "outer_kept"}); err != nil {
				return err
			}

			innerErr := runner.Run(
				outerCtx,
				func(innerCtx context.Context) error {
					if err := db.Items.Insert(innerCtx, &integrationItem{Name: "inner_rolled_back"}); err != nil {
						return err
					}
					return errors.New("inner fail")
				},
			)
			require.Error(t, innerErr)
			return nil
		},
	)
	require.NoError(t, err)

	_, err = db.Items.NoTracking().Where(ant.Eq(&integrationItems.Name, "outer_kept")).First(ctx)
	require.NoError(t, err)

	_, err = db.Items.NoTracking().Where(ant.Eq(&integrationItems.Name, "inner_rolled_back")).First(ctx)
	assert.ErrorIs(t, err, ant.ErrNotFound)
}
