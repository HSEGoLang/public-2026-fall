package dao

import (
	"context"
	"database/sql"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"

	"hse-go/10-Database/internal/pgfixture"
)

func TestDao(t *testing.T) {
	t.Cleanup(func() { goleak.VerifyNone(t) })
	dsn := pgfixture.Start(t)

	ctx := context.Background()

	dao, err := CreateDao(ctx, dsn)
	require.NoError(t, err)

	defer func() { _ = dao.Close() }()

	_, err = dao.Lookup(ctx, 42)
	require.ErrorIs(t, err, sql.ErrNoRows)

	const aliceName = "Alice O'Connor"

	aliceID, err := dao.Create(ctx, &User{Name: aliceName})
	require.NoError(t, err)
	bobID, err := dao.Create(ctx, &User{Name: "Bob"})
	require.NoError(t, err)
	charlieID, err := dao.Create(ctx, &User{Name: "Charlie"})
	require.NoError(t, err)

	require.Len(t, map[UserID]struct{}{aliceID: {}, bobID: {}, charlieID: {}}, 3)

	alice, err := dao.Lookup(ctx, aliceID)
	require.NoError(t, err)
	require.Equal(t, User{ID: aliceID, Name: aliceName}, alice)

	require.NoError(t, dao.Delete(ctx, bobID))

	_, err = dao.Lookup(ctx, bobID)
	require.ErrorIs(t, err, sql.ErrNoRows)

	require.NoError(t, dao.Update(ctx, &User{ID: charlieID, Name: "Chaplin"}))
	require.Error(t, dao.Update(ctx, &User{ID: 999, Name: "FooBar"}))

	users, err := dao.List(ctx)
	require.NoError(t, err)

	sort.Slice(users, func(i, j int) bool {
		return users[i].Name < users[j].Name
	})

	require.Equal(t, []User{
		{ID: aliceID, Name: aliceName},
		{ID: charlieID, Name: "Chaplin"},
	}, users)
}
