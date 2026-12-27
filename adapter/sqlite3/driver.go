//go:build !(netbsd && (386 || arm)) && !(openbsd && 386)

package sqlite3

import (
	"github.com/cockroachdb/errors"
	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

func connect(name string) (*sqlx.DB, error) {
	db, err := sqlx.Connect("sqlite", name)
	return db, errors.WithStack(err)
}
