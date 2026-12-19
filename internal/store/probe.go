package store

import (
	"database/sql"
	_ "modernc.org/sqlite"
)

func probe() (*sql.DB, error) { return sql.Open("sqlite", ":memory:") }
