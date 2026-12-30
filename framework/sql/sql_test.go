package sql

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMapNotFound(t *testing.T) {
	sentinel := errors.New("item not found")
	other := errors.New("connection lost")

	assert.NoError(t, MapNotFound(nil, sentinel))
	assert.ErrorIs(t, MapNotFound(fmt.Errorf("query: %w", pgx.ErrNoRows), sentinel), sentinel)
	assert.ErrorIs(t, MapNotFound(other, sentinel), other)
}

// openTestPool isolates each test in its own schema, so TEST_DATABASE_URL may name a shared database.
func openTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}

	admin, err := OpenPostgres(t.Context(), dsn)
	require.NoError(t, err)
	t.Cleanup(admin.Close)

	schema := fmt.Sprintf("hexag_test_%d", time.Now().UnixNano())
	_, err = admin.Exec(t.Context(), "CREATE SCHEMA "+schema)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		assert.NoError(t, err)
	})

	config, err := pgxpool.ParseConfig(dsn)
	require.NoError(t, err)
	config.ConnConfig.RuntimeParams["search_path"] = schema

	pool, err := pgxpool.NewWithConfig(t.Context(), config)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	return pool
}

func names(t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()

	rows, err := pool.Query(context.Background(), "SELECT name FROM item ORDER BY id")
	require.NoError(t, err)
	out, err := pgx.CollectRows(rows, pgx.RowTo[string])
	require.NoError(t, err)

	return out
}

func TestRunner(t *testing.T) {
	pool := openTestPool(t)
	runner := NewRunner(pool)
	boom := errors.New("boom")

	_, err := pool.Exec(t.Context(), "CREATE TABLE item (id bigint GENERATED ALWAYS AS IDENTITY, name text NOT NULL)")
	require.NoError(t, err)

	insert := func(ctx context.Context, name string) {
		_, err := Conn(ctx, pool).Exec(ctx, "INSERT INTO item (name) VALUES ($1)", name)
		require.NoError(t, err)
	}

	require.NoError(t, runner.Run(t.Context(), func(ctx context.Context) error {
		insert(ctx, "committed")
		return nil
	}))

	require.ErrorIs(t, runner.Run(t.Context(), func(ctx context.Context) error {
		insert(ctx, "rolled back")
		return boom
	}), boom)

	assert.Panics(t, func() {
		_ = runner.Run(t.Context(), func(ctx context.Context) error {
			insert(ctx, "panicked")
			panic("boom")
		})
	})

	canceled, cancel := context.WithCancel(t.Context())
	require.ErrorIs(t, runner.Run(canceled, func(ctx context.Context) error {
		insert(ctx, "canceled")
		cancel()
		return boom
	}), boom)

	require.NoError(t, runner.Run(t.Context(), func(ctx context.Context) error {
		insert(ctx, "outer")
		require.ErrorIs(t, runner.Run(ctx, func(ctx context.Context) error {
			insert(ctx, "inner")
			return boom
		}), boom)
		return nil
	}))

	assert.Equal(t, []string{"committed", "outer"}, names(t, pool))
	assert.Zero(t, pool.Stat().AcquiredConns())
}

func TestMigrate(t *testing.T) {
	pool := openTestPool(t)
	files := fstest.MapFS{
		"0001_item.up.sql":   {Data: []byte("CREATE TABLE item (id bigint, name text); INSERT INTO item VALUES (1, 'first');")},
		"0001_item.down.sql": {Data: []byte("DROP TABLE item;")},
		"0002_seed.up.sql":   {Data: []byte("INSERT INTO item VALUES (2, 'second');")},
	}

	errs := make([]error, 4)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() { errs[i] = Migrate(t.Context(), pool, files) })
	}
	wg.Wait()
	for _, err := range errs {
		require.NoError(t, err)
	}
	assert.Equal(t, []string{"first", "second"}, names(t, pool))

	files["0003_bad.up.sql"] = &fstest.MapFile{Data: []byte("INSERT INTO item VALUES (3, 'third'); SELECT nope;")}
	require.ErrorContains(t, Migrate(t.Context(), pool, files), "0003_bad.up.sql")
	assert.Equal(t, []string{"first", "second"}, names(t, pool))

	files["0003_bad.up.sql"] = &fstest.MapFile{Data: []byte("INSERT INTO item VALUES (3, 'third');")}
	require.NoError(t, Migrate(t.Context(), pool, files))
	assert.Equal(t, []string{"first", "second", "third"}, names(t, pool))
}
