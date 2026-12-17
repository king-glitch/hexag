package ports

import (
	"context"
	"time"
)

type ExampleRepository interface {
	Create(ctx context.Context, example Example, at time.Time) (int64, error)
	Get(ctx context.Context, id int64) (Example, error)
}
