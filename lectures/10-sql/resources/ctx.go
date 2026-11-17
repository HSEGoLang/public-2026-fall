package resources

import (
	"context"
	"database/sql"
	"time"
)

func CheckDatabase(db *sql.DB) error {
	return db.Ping()
}

func CheckDatabaseFix(ctx context.Context, db *sql.DB) error {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()

	return db.PingContext(ctx)
}
