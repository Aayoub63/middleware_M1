package models

import "time"

// Event représente un événement (cours) parsé depuis iCal
type Event struct {
	ID          string    `json:"id"`
	AgendaID    string    `json:"agenda_id"`
	UID         string    `json:"uid"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Location    string    `json:"location"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	LastUpdated time.Time `json:"last_updated"`
}

// Agenda représente un agenda depuis l'API Config
type Agenda struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Group   string `json:"group"`
	UCAID   string `json:"uca_id"`
	Enabled bool   `json:"enabled"`
}



