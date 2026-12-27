//go:build (netbsd && (386 || arm)) || (openbsd && 386)

package sqlite3

import (
	"fmt"
	"runtime"

	"github.com/jmoiron/sqlx"
)

// Keep the other database commands available on targets unsupported by modernc.org/sqlite.
func connect(string) (*sqlx.DB, error) {
	return nil, fmt.Errorf("SQLite is unavailable on %s/%s", runtime.GOOS, runtime.GOARCH)
}
