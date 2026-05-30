package models

import "time"

type Event struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	AgendaID    string    `json:"agenda_id"`
	UID         string    `json:"uid"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Location    string    `json:"location"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	LastUpdated time.Time `json:"last_updated"`
}