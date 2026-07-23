package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// DB is the shared connection used by the models package.
var DB *sql.DB

// Open connects to the SQLite file at path and stores the handle in DB.
// foreign_keys is enabled per connection because SQLite defaults it to OFF,
// which would silently skip the voucher_seats -> vouchers constraint.
func Open(path string) error {
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)", path)

	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return fmt.Errorf("open sqlite: %w", err)
	}

	if err := conn.Ping(); err != nil {
		conn.Close()
		return fmt.Errorf("ping sqlite: %w", err)
	}

	DB = conn
	return nil
}

// Close releases the shared connection.
func Close() error {
	if DB == nil {
		return nil
	}
	return DB.Close()
}
