package postgres

import (
	"context"

	hexsql "github.com/king-glitch/hexag/framework/sql"
	"github.com/skudra-go/ant"

	"{{MODULE_PATH}}/internal/ports"
)

type DB struct {
	ant.Context
	Examples ant.Table[ports.Example]
}

func Open(ctx context.Context, dsn string) (*DB, error) {
	return hexsql.OpenPostgres[DB](ctx, dsn)
}
