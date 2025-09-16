package repository

import (
	"context"
	_ "log"
	"shopflow/analitycs/db"
	"shopflow/analitycs/models"
	"time"

	_ "github.com/ClickHouse/clickhouse-go/v2"
)

type EventRepository struct{}

func NewEventRepository() *EventRepository {
	return &EventRepository{}
}

func (r *EventRepository) Save(event *models.Event) error {
	return db.CH.Exec(context.Background(),
		"INSERT INTO analytics.events (event_id, type, user_id, payload, received_at) VALUES (?, ?, ?, ?, ?)",
		event.EventID, event.Type, event.UserID, event.Payload, event.ReceivedAt,
	)
}

func (r *EventRepository) CountByType(eventType string, since time.Time) (int64, error) {
	var count int64
	err := db.CH.QueryRow(context.Background(),
		"SELECT count() FROM analytics.events WHERE type = ? AND received_at >= ?",
		eventType, since,
	).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}
