package models

import "time"

// EventModification représente une modification détectée dans un événement
type EventModification struct {
	EventID      string    `json:"event_id"`
	AgendaID     string    `json:"agenda_id"`
	ModificationType string `json:"modification_type"` // "NEW", "LOCATION_CHANGED", "TIME_CHANGED", "CANCELLED"
	OldValue     string    `json:"old_value,omitempty"`
	NewValue     string    `json:"new_value,omitempty"`
	Event        Event     `json:"event"`
	DetectedAt   time.Time `json:"detected_at"`
}


