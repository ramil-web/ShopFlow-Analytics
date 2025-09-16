package db

import (
	"log"

	clickhouse "github.com/ClickHouse/clickhouse-go"
)

var CH clickhouse.Conn // интерфейс Conn для v1 драйвера

func InitClickHouse() {
	var err error
	CH, err = clickhouse.OpenDirect("tcp://127.0.0.1:9000?database=analytics&username=default&password=")
	if err != nil {
		log.Fatal("ClickHouse connection error:", err)
	}

	// Проверка соединения
	if err := CH.Ping(); err != nil {
		log.Fatal("ClickHouse ping error:", err)
	}

	log.Println("ClickHouse connected successfully!")
}
