package models

import "time"

// Alert représente une alerte depuis l'API Config
type Alert struct {
	ID       string `json:"id"`
	AgendaID string `json:"agenda_id"`
	Email    string `json:"email"`
	Type     string `json:"type"` // "all", "room_change", "new_course"
	Enabled  bool   `json:"enabled"`
}

// EventModification représente une modification d'événement
type EventModification struct {
	EventID          string    `json:"event_id"`
	AgendaID         string    `json:"agenda_id"`
	ModificationType string    `json:"modification_type"`
	OldValue         string    `json:"old_value,omitempty"`
	NewValue         string    `json:"new_value,omitempty"`
	Event            Event     `json:"event"`
	DetectedAt       time.Time `json:"detected_at"`
}

// Event représente un événement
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

// MailTemplateData représente les données pour le template
type MailTemplateData struct {
	EventName        string
	ModificationType string
	OldValue         string
	NewValue         string
	Location         string
	StartTime        string
	EndTime          string
}


