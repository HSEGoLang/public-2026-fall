package sqlx

import (
	"context"

	"github.com/jmoiron/sqlx"
)

func Insert(ctx context.Context, db *sqlx.DB, name string) error {
	_, err := db.NamedExecContext(
		ctx,
		"INSERT INTO users (name) VALUES (:name)",
		map[string]any{"name": name},
	)

	return err
}
