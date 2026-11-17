package hasql

import (
	"context"
	"database/sql"

	_ "github.com/jackc/pgx/v5/stdlib" // Registers the pgx database/sql driver.
	"golang.yandex/hasql"
	"golang.yandex/hasql/checkers"
)

func Open(fooDSN, barDSN string) (*hasql.Cluster, error) {
	dbFoo, err := sql.Open("pgx", fooDSN)
	if err != nil {
		return nil, err
	}

	dbBar, err := sql.Open("pgx", barDSN)
	if err != nil {
		_ = dbFoo.Close()
		return nil, err
	}

	nodes := []hasql.Node{
		hasql.NewNode("foo", dbFoo),
		hasql.NewNode("bar", dbBar),
	}

	cluster, err := hasql.NewCluster(nodes, checkers.PostgreSQL)
	if err != nil {
		_ = dbFoo.Close()
		_ = dbBar.Close()
	}

	return cluster, err
}

func PrimaryPing(ctx context.Context, cluster *hasql.Cluster) error {
	node, err := cluster.WaitForPrimary(ctx)
	if err != nil {
		return err
	}

	return node.DB().PingContext(ctx)
}
