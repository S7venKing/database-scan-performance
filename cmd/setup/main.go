package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()

	dsn := os.Getenv("POSTGRES_DSN")

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	rows := 100000

	if v := os.Getenv("SEED_ROWS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			rows = n
		}
	}

	fmt.Println("Creating table...")

	_, err = pool.Exec(ctx, `
DROP TABLE IF EXISTS orders;

CREATE TABLE orders
(
    id BIGSERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL,
    status VARCHAR(20) NOT NULL,
    created_at TIMESTAMP NOT NULL,
    total NUMERIC(12,2) NOT NULL
);
`)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Seeding %d rows...\n", rows)

	_, err = pool.Exec(ctx, fmt.Sprintf(`
INSERT INTO orders
(
    user_id,
    status,
    created_at,
    total
)
SELECT
    (random() * 50000)::int + 1,
    (
        ARRAY[
            'PENDING',
            'PAID',
            'SHIPPED',
            'CANCELLED'
        ]
    )[floor(random() * 4 + 1)],
    NOW() - (random() * interval '365 days'),
    round((random() * 1000)::numeric, 2)
FROM generate_series(1, %d);
`, rows))

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Running ANALYZE...")

	_, err = pool.Exec(ctx, `
ANALYZE orders;
`)
	if err != nil {
		log.Fatal(err)
	}

	var count int64

	err = pool.QueryRow(
		ctx,
		`SELECT COUNT(*) FROM orders`,
	).Scan(&count)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Done. Seeded %d rows\n", count)
}
