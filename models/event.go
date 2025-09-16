package models

import "time"

type Event struct {
	EventID    string
	Type       string
	UserID     string
	Payload    string
	ReceivedAt time.Time
}
