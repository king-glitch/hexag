package sql

import (
	"github.com/pkg/errors"
	"github.com/skudra-go/ant"
)

func MapNotFound(err error, notFound error) error {
	if errors.Is(err, ant.ErrNotFound) {
		return notFound
	}

	return err
}
