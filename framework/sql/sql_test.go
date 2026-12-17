package sql

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"testing"

	"github.com/skudra-go/ant"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testItem struct {
	ant.Base
	Name string
}

type testDB struct {
	ant.Context
	Items ant.Table[testItem]
}

func TestMapNotFound(t *testing.T) {
	sentinel := errors.New("item not found")
	other := errors.New("connection lost")

	assert.NoError(t, MapNotFound(nil, sentinel))
	assert.ErrorIs(t, MapNotFound(ant.ErrNotFound, sentinel), sentinel)
	assert.ErrorIs(
		t,
		MapNotFound(fmt.Errorf("query: %w", ant.ErrNotFound), sentinel),
		sentinel,
	)
	assert.ErrorIs(t, MapNotFound(other, sentinel), other)
}

func TestRunnerUnopenedDB(t *testing.T) {
	runner := NewRunner(&testDB{})
	err := runner.Run(
		context.Background(),
		func(ctx context.Context) error {
			return nil
		},
	)
	require.Error(t, err)
	assert.ErrorIs(t, err, ant.ErrNotOpen)
}

func TestRunMigratePostgresHelp(t *testing.T) {
	err := RunMigratePostgres[testDB](
		context.Background(),
		[]string{"--help"},
	)
	assert.ErrorIs(t, err, flag.ErrHelp)
}
