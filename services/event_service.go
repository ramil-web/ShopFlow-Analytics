package service

import (
	"shopflow/analitycs/models"
	"shopflow/analitycs/repository"
	"time"
)

type EventService struct {
	repo *repository.EventRepository
}

func NewEventService(repo *repository.EventRepository) *EventService {
	return &EventService{repo: repo}
}

func (s *EventService) SaveEvent(event *models.Event) error {
	// Здесь можно добавить валидацию, логирование, фильтры
	return s.repo.Save(event)
}

// Исправлено: теперь конвертируем int64 в time.Time
func (s *EventService) GetEventCount(eventType string, sinceUnix int64) (int64, error) {
	since := time.Unix(sinceUnix, 0)
	return s.repo.CountByType(eventType, since)
}
