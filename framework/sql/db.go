package sql

import (
	"context"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pkg/errors"
	"github.com/skudra-go/ant"
	"github.com/skudra-go/ant/dialect"
	antpostgres "github.com/skudra-go/ant/dialect/postgres"
)

func Open[DB any](
	ctx context.Context,
	d dialect.Dialect,
	dsn string,
	options ...ant.Option,
) (*DB, error) {
	db, err := ant.Open[DB](
		ctx,
		d,
		dsn,
		options...,
	)
	if err != nil {
		return nil, errors.Wrap(err, "failed to open sql database")
	}

	return db, nil
}

func OpenPostgres[DB any](
	ctx context.Context,
	dsn string,
	options ...ant.Option,
) (*DB, error) {
	db, err := ant.Open[DB](
		ctx,
		antpostgres.Dialect,
		dsn,
		options...,
	)
	if err != nil {
		return nil, errors.Wrap(err, "failed to open postgres database")
	}

	return db, nil
}
