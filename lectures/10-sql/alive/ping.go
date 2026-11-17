package alive

import (
	"context"
	"database/sql"

	_ "github.com/jackc/pgx/v5/stdlib" // Регистрирует драйвер pgx.
)

func IsItAliveQuestionMark(ctx context.Context, dsn string) error {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	return db.PingContext(ctx)
}
