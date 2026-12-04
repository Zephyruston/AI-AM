package eventstore

import (
	"database/sql"
	"errors"
)

func errorsIsNotFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}
