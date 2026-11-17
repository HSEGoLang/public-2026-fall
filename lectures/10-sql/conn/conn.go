package conn

import (
	"context"
	"database/sql"
)

func Conn(ctx context.Context, db *sql.DB) (int, error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return 0, err
	}
	defer conn.Close()

	var pid int

	err = conn.QueryRowContext(ctx, "SELECT pg_backend_pid()").Scan(&pid)

	return pid, err
}
