package prepare

import (
	"context"
	"database/sql"
)

func Prepare(ctx context.Context, db *sql.DB, ids []int64) ([]string, error) {
	stmt, err := db.PrepareContext(ctx, "SELECT name FROM users WHERE id = $1")
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	names := make([]string, 0, len(ids))
	for _, id := range ids {
		var name string
		if err := stmt.QueryRowContext(ctx, id).Scan(&name); err != nil {
			return nil, err
		}

		names = append(names, name)
	}

	return names, nil
}
