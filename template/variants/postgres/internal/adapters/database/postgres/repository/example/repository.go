package example

import (
	"context"
	"time"

	hexsql "github.com/king-glitch/hexag/framework/sql"
	"github.com/pkg/errors"
	"github.com/skudra-go/ant"

	"{{MODULE_PATH}}/internal/adapters/database/postgres"
	"{{MODULE_PATH}}/internal/ports"
)

type Repository struct {
	db *postgres.DB
}

func NewRepository(db *postgres.DB) ports.ExampleRepository {
	return Repository{db: db}
}

func (r Repository) Create(ctx context.Context, example ports.Example, at time.Time) (int64, error) {
	example.CreatedAt = at
	example.UpdatedAt = at

	if err := r.db.Examples.Insert(ctx, &example); err != nil {
		return 0, errors.Wrap(err, "failed to insert example")
	}

	return example.ID, nil
}

func (r Repository) Get(ctx context.Context, id int64) (ports.Example, error) {
	example, err := r.db.Examples.NoTracking().Where(ant.Eq(&ports.Examples.ID, id)).First(ctx)
	if err != nil {
		return ports.Example{}, errors.Wrap(hexsql.MapNotFound(err, ports.ErrExampleNotFound), "failed to find example")
	}

	return *example, nil
}
