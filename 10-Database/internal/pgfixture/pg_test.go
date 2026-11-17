package pgfixture_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hse-go/10-Database/internal/pgfixture"
)

func TestLocalPostgres(t *testing.T) {
	dsn := pgfixture.Start(t)
	ctx := context.Background()

	conn, err := pgx.Connect(ctx, dsn)
	require.NoError(t, err)

	defer func() { _ = conn.Close(ctx) }()

	require.NoError(t, conn.Ping(ctx))

	_, err = conn.Exec(ctx, `CREATE TEMP TABLE users (id SERIAL PRIMARY KEY, name TEXT);`)
	require.NoError(t, err)

	_, err = conn.Exec(ctx, `INSERT INTO users (name) VALUES ($1);`, "Fedor")
	require.NoError(t, err)

	row := conn.QueryRow(ctx, `SELECT id, name FROM users LIMIT 1;`)

	var (
		id   int
		name string
	)

	require.NoError(t, row.Scan(&id, &name))
	require.Equal(t, 1, id)
	require.Equal(t, "Fedor", name)
}
