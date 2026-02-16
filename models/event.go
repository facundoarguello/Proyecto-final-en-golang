package models

import (
	"fmt"
	"project/final/db"
	"time"
)

type Event struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name" binding:"required"`
	Description string    `json:"description" binding:"required"`
	Location    string    `json:"location" binding:"required"`
	Datetime    time.Time `json:"datetime" binding:"required"`
	UserID      int64     `json:"user_id"`
}

var events []Event = []Event{}

func EventSave(insertEvent *Event) (*Event, error) {
	query := `INSERT INTO events (name, description, location, datetime, user_id) VALUES (?, ?, ?, ?, ?)`
	id, err := db.Insert(query, insertEvent.Name, insertEvent.Description, insertEvent.Location, insertEvent.Datetime, insertEvent.UserID)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	insertEvent.ID = id
	return insertEvent, nil
}
func (e Event) IsOwner(userId int64) bool {
	return e.UserID == userId
}

func (e *Event) Modify(newEvent Event) error {
	e.Name = newEvent.Name
	e.Description = newEvent.Description
	e.Location = newEvent.Location
	e.Datetime = newEvent.Datetime
	return nil
}
func GetAllEvents() ([]Event, error) {
	query := "SELECT * FROM events"
	events, err := db.ExecuteQuery[Event](query, transfromRow)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	return events, nil
}

type Scannable interface {
	Scan(dest ...any) error
}

func transfromRow[T Scannable](rows T) (Event, error) {
	var event Event
	err := rows.Scan(&event.ID, &event.Name, &event.Description, &event.Location, &event.Datetime, &event.UserID)
	if err != nil {
		return event, err
	}
	return event, nil
}
func GetEventById(id int64) (*Event, error) {
	query := "SELECT * FROM events WHERE id = ?"
	event, err := db.ExecuteQueryRow[Event](query, transfromRow, id)
	if err != nil {
		return nil, err
	}

	return &event, nil
}

func UpdateNewEvent(newEvent Event) (*Event, error) {
	query := `UPDATE events SET name = ?, description = ?, location = ?, datetime = ?, user_id = ? WHERE id = ?`
	_, err := db.Insert(query, newEvent.Name, newEvent.Description, newEvent.Location, newEvent.Datetime, newEvent.UserID, newEvent.ID)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	return &newEvent, nil
}

func DeleteEvent(event Event) error {
	query := `DELETE FROM events WHERE id = ?`
	_, err := db.Insert(query, event.ID)
	if err != nil {
		fmt.Println(err)
		return err
	}
	return nil
}

func RegisterForEvent(eventId int64, userId int64) error {
	query := `INSERT INTO registrations (event_id, user_id) VALUES (?, ?)`
	_, err := db.Insert(query, eventId, userId)
	if err != nil {
		fmt.Println(err)
		return err
	}
	return nil
}

func CancelRegistration(eventId int64, userId int64) error {
	query := `DELETE FROM registrations WHERE event_id = ? AND user_id = ?`
	_, err := db.Insert(query, eventId, userId)
	if err != nil {
		fmt.Println(err)
		return err
	}
	return nil
}
