package tx

import (
	"context"
	"database/sql"
)

const (
	update = "UPDATE users SET name = $1 WHERE id = $2 RETURNING id"
	audit  = "INSERT INTO name_changes (user_id, new_name) VALUES ($1, $2)"
)

func Begin(ctx context.Context, db *sql.DB, id int64, name string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var updatedID int64

	if err = tx.QueryRowContext(ctx, update, name, id).Scan(&updatedID); err != nil {
		return err
	}

	if _, err = tx.ExecContext(ctx, audit, updatedID, name); err != nil {
		return err
	}

	return tx.Commit()
}
