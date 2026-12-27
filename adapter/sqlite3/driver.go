//go:build !(netbsd && (386 || arm)) && !(openbsd && 386)

package sqlite3

import (
	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

func connect(name string) (*sqlx.DB, error) {
	return sqlx.Connect("sqlite", name)
}
