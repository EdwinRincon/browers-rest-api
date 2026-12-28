package persistence

import (
	"errors"

	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/jackc/pgx/v5/pgconn"
)

// PostgreSQL error codes
const (
	restrictViolation   = "23001" // A delete that ON DELETE RESTRICT forbids, since PostgreSQL 18
	foreignKeyViolation = "23503"
	uniqueViolation     = "23505"
	checkViolation      = "23514"
)

// translateWriteError turns the constraints that a create or an update breaks into domain errors.
func translateWriteError(err error) error {
	switch pgErrorCode(err) {
	case uniqueViolation:
		return domain.ErrRecordAlreadyExists
	case foreignKeyViolation, checkViolation:
		return domain.ErrInvalidData
	default:
		return err
	}
}

// translateDeleteError tells when a record cannot be deleted because others refer to it.
func translateDeleteError(err error) error {
	switch pgErrorCode(err) {
	case restrictViolation, foreignKeyViolation:
		return domain.ErrRecordInUse
	default:
		return err
	}
}

func pgErrorCode(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}
