package eventRepository

import (
	"database/sql"
	"project/final/models"
)

type IEventRepository interface {
	CreateEvent(event models.Event) error
	GetAllEvents() ([]models.Event, error)
	GetEventById(id int64) (*models.Event, error)
	UpdateEvent(event models.Event) error
	DeleteEvent(event models.Event) error
}

type EventRepository struct {
	DB *sql.DB
}
