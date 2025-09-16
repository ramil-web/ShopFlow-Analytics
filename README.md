# Analytics Service

Microservice for collecting and storing events using **RabbitMQ** and **ClickHouse**.

---

## Features

- Receive events from other microservices via RabbitMQ.
- Store events in ClickHouse for fast analytics queries.
- Fully autonomous, independent from other services.
- Provides a simple way to test event ingestion.

---

## Requirements

- Go 1.21+
- ClickHouse 23+ (or compatible)
- RabbitMQ
- Git

---

## Environment Variables

Create a `.env` file in the root folder:

