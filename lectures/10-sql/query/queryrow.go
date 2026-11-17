package query

import (
	"context"
	"database/sql"
)

const byID = "SELECT name FROM users WHERE id = $1"

func NameByID(ctx context.Context, db *sql.DB, id int64) (string, error) {
	var name string

	err := db.QueryRowContext(ctx, byID, id).Scan(&name)

	return name, err
}
