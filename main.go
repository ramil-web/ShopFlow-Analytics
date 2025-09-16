package main

import (
	"context"
	"log"

	"github.com/ClickHouse/clickhouse-go/v2"
)

func main() {
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{"127.0.0.1:9000"},
		Auth: clickhouse.Auth{
			Database: "analytics",
			Username: "default",
			Password: "",
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	err = conn.Exec(ctx, `
        CREATE TABLE IF NOT EXISTS analytics.events (
            id UUID DEFAULT generateUUIDv4(),
            type String,
            payload String,
            created_at DateTime DEFAULT now()
        ) ENGINE = MergeTree()
        ORDER BY (created_at)
    `)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Table created successfully!")
}
