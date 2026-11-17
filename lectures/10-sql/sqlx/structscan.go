package sqlx

import (
	"context"

	"github.com/jmoiron/sqlx"
)

type User struct {
	ID   int64  `db:"id"`
	Name string `db:"name"`
}

func Example(ctx context.Context, db *sqlx.DB, minID int64) ([]User, error) {
	const query = "SELECT id, name FROM users WHERE id >= $1 ORDER BY id"

	rows, err := db.QueryxContext(ctx, query, minID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User

	for rows.Next() {
		var user User
		if err := rows.StructScan(&user); err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}
