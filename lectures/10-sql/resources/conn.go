package resources

import (
	"context"
	"database/sql"
)

func PingOnConnection(ctx context.Context, db *sql.DB) error {
	c, err := db.Conn(ctx)
	if err != nil {
		return err
	}

	return c.PingContext(ctx)
}

func PingOnConnectionFix(ctx context.Context, db *sql.DB) error {
	c, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer c.Close()

	return c.PingContext(ctx)
}
