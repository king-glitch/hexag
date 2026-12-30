package sql

import (
	"github.com/jackc/pgx/v5"
	"github.com/pkg/errors"
)

func MapNotFound(err error, notFound error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound
	}

	return err
}
