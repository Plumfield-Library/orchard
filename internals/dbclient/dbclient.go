package dbclient

import (
	"database/sql"
	"library-catalog/internals/db"

	"strings"

	"github.com/metalblueberry/console"

	_ "modernc.org/sqlite"
)

type DbClient struct {
	conn  *db.Queries
	sqlDB *sql.DB
}

func NewNullString(s string) sql.NullString {
	return sql.NullString{
		String: s,
		Valid:  s != "",
	}
}

func New(URL string) (*DbClient, error) {
	if URL == ":memory:" {
		URL = "file::memory:?_pragma=foreign_keys(1)"
	} else {
		URL = URL + "?_pragma=foreign_keys(1)"
	}
	conn, err := sql.Open("sqlite", URL)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(URL, ":memory:") {
		conn.SetMaxOpenConns(1)
	}
	connection := db.New(conn)
	return &DbClient{
		conn:  connection,
		sqlDB: conn,
	}, nil
}

func (d *DbClient) Close() error {
	return d.sqlDB.Close()
}

// DangerouslySetSQL allows you to run arbitrary SQL against the database. It is recomended for testing use only
// (ie, to create testing tables on an in-memory database). It accepts a boolean switch for disabling the warning
// message during testing. It also accepts the sql and a list of arguments to pass to sql.Exec
func (d *DbClient) DangerouslySetSQL(testing bool, sql string, args ...any) (sql.Result, error) {
	if !testing {
		console.Warn("Running arbitrary SQL...")
	}
	return d.sqlDB.Exec(sql, args...)
}
