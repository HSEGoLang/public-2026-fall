package resources

import (
	"context"
	"database/sql"
	"fmt"
)

const (
	usersQuery   = "SELECT id, name FROM users ORDER BY id"
	addressQuery = "SELECT address FROM addresses WHERE user_id = $1"
)

type userAddress struct {
	id      int64
	name    string
	address string
}

func PrintUserAddresses(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, usersQuery)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var user userAddress
		if err := rows.Scan(&user.id, &user.name); err != nil {
			return err
		}

		row := db.QueryRowContext(ctx, addressQuery, user.id)
		if err := row.Scan(&user.address); err != nil {
			return err
		}

		fmt.Println(user.id, user.name, user.address)
	}

	return rows.Err()
}

func PrintAddressesInTwoSteps(ctx context.Context, db *sql.DB) error {
	users, err := listUsers(ctx, db)
	if err != nil {
		return err
	}

	for _, user := range users {
		row := db.QueryRowContext(ctx, addressQuery, user.id)
		if err := row.Scan(&user.address); err != nil {
			return err
		}

		fmt.Println(user.id, user.name, user.address)
	}

	return nil
}

func listUsers(ctx context.Context, db *sql.DB) ([]userAddress, error) {
	rows, err := db.QueryContext(ctx, usersQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []userAddress

	for rows.Next() {
		var user userAddress
		if err := rows.Scan(&user.id, &user.name); err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	return users, rows.Err()
}

const joinQuery = `
	SELECT u.id, u.name, a.address
	FROM users AS u
	JOIN addresses AS a ON a.user_id = u.id
	ORDER BY u.id`

func PrintAddressesWithJoin(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, joinQuery)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var user userAddress
		if err := rows.Scan(&user.id, &user.name, &user.address); err != nil {
			return err
		}

		fmt.Println(user.id, user.name, user.address)
	}

	return rows.Err()
}
