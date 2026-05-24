package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS users (
			id         TEXT PRIMARY KEY,
			name       TEXT        NOT NULL,
			email      TEXT        NOT NULL UNIQUE,
			created_at TIMESTAMPTZ NOT NULL
		);

		CREATE TABLE IF NOT EXISTS orders (
			id           TEXT        PRIMARY KEY,
			user_id      TEXT        NOT NULL REFERENCES users(id),
			total_amount BIGINT      NOT NULL,
			currency     CHAR(3)     NOT NULL,
			status       TEXT        NOT NULL,
			created_at   TIMESTAMPTZ NOT NULL
		);

		CREATE TABLE IF NOT EXISTS order_items (
			id         TEXT    PRIMARY KEY,
			order_id   TEXT    NOT NULL REFERENCES orders(id),
			product_id TEXT    NOT NULL,
			name       TEXT    NOT NULL,
			quantity   INT     NOT NULL,
			price      BIGINT  NOT NULL,
			currency   CHAR(3) NOT NULL
		);
	`)
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	return nil
}
