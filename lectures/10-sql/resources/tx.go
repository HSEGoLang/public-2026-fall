package resources

import (
	"context"
	"database/sql"
)

func UpdateName(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, "UPDATE users SET name = $1 WHERE id = 1", "Surl/Tesh-echer")
	if err != nil {
		return err
	}

	return tx.Commit()
}

func UpdateNameFix(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.ExecContext(ctx, "UPDATE users SET name = $1 WHERE id = 1", "Surl/Tesh-echer")
	if err != nil {
		return err
	}

	return tx.Commit()
}

func ReadInTransaction(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var name string

	return db.QueryRowContext(ctx, "SELECT name FROM users WHERE id = 1").Scan(&name)
}

func ReadInTransactionFix(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var name string

	return tx.QueryRowContext(ctx, "SELECT name FROM users WHERE id = 1").Scan(&name)
}
