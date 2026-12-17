package sql

import (
	"context"

	antpostgres "github.com/skudra-go/ant/dialect/postgres"
	"github.com/skudra-go/ant/migrate"
)

func MigratePostgres[DB any](config ...migrate.Config) {
	migrate.Main[DB](antpostgres.Dialect, config...)
}

func RunMigratePostgres[DB any](
	ctx context.Context,
	args []string,
	config ...migrate.Config,
) error {
	return migrate.Run[DB](
		ctx,
		antpostgres.Dialect,
		args,
		config...,
	)
}
