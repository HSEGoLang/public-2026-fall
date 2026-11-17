package query

import (
	"context"
	"database/sql"
	"fmt"
)

func Query(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, "SELECT id, name FROM users ORDER BY id")
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			id   int64
			name string
		)

		if err := rows.Scan(&id, &name); err != nil {
			return err
		}

		fmt.Printf("%d: %s\n", id, name)
	}

	return rows.Err()
}
