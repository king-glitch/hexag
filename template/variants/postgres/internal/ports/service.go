package ports

import (
	"context"
	"time"

	serviceerrors "github.com/king-glitch/hexag/framework/api/service/errors"
)

type ExampleService interface {
	Get(ctx context.Context, id int64) (Example, *serviceerrors.ServiceError)
	Create(ctx context.Context, name string, at time.Time) (Example, *serviceerrors.ServiceError)
}
