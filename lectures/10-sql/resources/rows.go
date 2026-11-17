package resources

import (
	"context"
	"database/sql"
	"fmt"
)

func ReadFirstUser(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, "SELECT id, name FROM users ORDER BY id")
	if err != nil {
		return err
	}

	if rows.Next() {
		var (
			id   int64
			name string
		)

		if err := rows.Scan(&id, &name); err != nil {
			return err
		}

		fmt.Println(id, name)
	}

	return rows.Err()
}

func ReadFirstUserFix(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, "SELECT id, name FROM users ORDER BY id")
	if err != nil {
		return err
	}
	defer rows.Close()

	if rows.Next() {
		var (
			id   int64
			name string
		)

		if err := rows.Scan(&id, &name); err != nil {
			return err
		}

		fmt.Println(id, name)
	}

	return rows.Err()
}
