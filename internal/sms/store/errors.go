package store

import (
	"errors"

	"github.com/go-sql-driver/mysql"
)

// templateExtCodeLimit separates long-lived template scenes (0-99999) from
// campaign scenes, matching the gateway contract.
const templateExtCodeLimit int64 = 99999

// ErrTemplateExtCodeExhausted means the long-lived ext-code range is full.
var ErrTemplateExtCodeExhausted = errors.New("store: template ext code range exhausted")

// IsDuplicateKey reports whether err is a MySQL duplicate-entry error.
func IsDuplicateKey(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}
