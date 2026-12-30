package example

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	hexsql "github.com/king-glitch/hexag/framework/sql"
	"github.com/pkg/errors"

	"{{MODULE_PATH}}/internal/adapters/database/postgres/sqlc/generated"
	"{{MODULE_PATH}}/internal/ports"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) ports.ExampleRepository {
	return Repository{pool: pool}
}

func (r Repository) queries(ctx context.Context) *generated.Queries {
	return generated.New(hexsql.Conn(ctx, r.pool))
}

func (r Repository) Create(ctx context.Context, example ports.Example, at time.Time) (ports.Example, error) {
	row, err := r.queries(ctx).CreateExample(
		ctx,
		generated.CreateExampleParams{
			Name: example.Name,
			At:   at,
		},
	)
	if err != nil {
		return ports.Example{}, errors.Wrap(err, "failed to insert example")
	}

	return mapExample(row), nil
}

func (r Repository) Get(ctx context.Context, id int64) (ports.Example, error) {
	row, err := r.queries(ctx).GetExample(ctx, id)
	if err != nil {
		return ports.Example{}, errors.Wrap(hexsql.MapNotFound(err, ports.ErrExampleNotFound), "failed to find example")
	}

	return mapExample(row), nil
}

func mapExample(row generated.Example) ports.Example {
	return ports.Example{
		ID:        row.ID,
		Name:      row.Name,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}
