package service

import (
	"errors"

	"github.com/go-sql-driver/mysql"
)

var (
	ErrClienteAlreadyExists = errors.New("client already exists")
	ErrInvalidReference     = errors.New("referenced resource does not exist")
	ErrResourceInUse        = errors.New("resource is still referenced")
)

func isMySQLError(err error, code uint16) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == code
}
func isDuplicateError(err error) bool { return isMySQLError(err, 1062) }

func isInvalidReferenceError(err error) bool { return isMySQLError(err, 1452) }

func isReferencedError(err error) bool { return isMySQLError(err, 1451) }
