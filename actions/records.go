package actions

import (
	"errors"

	"go.laravel.com/db"
)

// IsRecordInUse reports whether a delete failed because other records reference the row.
func IsRecordInUse(err error) bool {
	if db.FailureOf(err) == db.ForeignKeyViolation {
		return true
	}

	// PostgreSQL 18 reports RESTRICT constraints as 23001, which db.FailureOf doesn't recognize...
	state, ok := errors.AsType[interface {
		error
		SQLState() string
	}](err)

	return ok && state.SQLState() == "23001"
}
