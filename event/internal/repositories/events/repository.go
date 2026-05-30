package events

import (
	"time"

	"timetable-alerter/event/internal/helpers"
	"timetable-alerter/event/internal/models"
)

// GetAllEvents retrieves all events from the database
func GetAllEvents() ([]models.Event, error) {
	db, err := helpers.OpenDB()
	if err != nil {
		return nil, err
	}
	defer helpers.CloseDB(db)

	rows, err := db.Query("SELECT id, agenda_id, uid, title, description, location, start_time, end_time, last_updated FROM events")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// parsing events in object slice
	eventsList := []models.Event{}
	for rows.Next() {
		var event models.Event
		var startTime, endTime, lastUpdated string

		err = rows.Scan(&event.ID, &event.AgendaID, &event.UID, &event.Title, &event.Description, &event.Location, &startTime, &endTime, &lastUpdated)
		if err != nil {
			return nil, err
		}

		// Parse datetime strings to time.Time
		event.StartTime, err = time.Parse("2006-01-02 15:04:05", startTime)
		if err != nil {
			// Try alternative format
			event.StartTime, err = time.Parse(time.RFC3339, startTime)
			if err != nil {
				return nil, err
			}
		}

		event.EndTime, err = time.Parse("2006-01-02 15:04:05", endTime)
		if err != nil {
			event.EndTime, err = time.Parse(time.RFC3339, endTime)
			if err != nil {
				return nil, err
			}
		}

		event.LastUpdated, err = time.Parse("2006-01-02 15:04:05", lastUpdated)
		if err != nil {
			event.LastUpdated, err = time.Parse(time.RFC3339, lastUpdated)
			if err != nil {
				return nil, err
			}
		}

		eventsList = append(eventsList, event)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return eventsList, nil
}

// GetEventById retrieves an event by its ID
func GetEventById(id string) (*models.Event, error) {
	db, err := helpers.OpenDB()
	if err != nil {
		return nil, err
	}
	defer helpers.CloseDB(db)

	row := db.QueryRow("SELECT id, agenda_id, uid, title, description, location, start_time, end_time, last_updated FROM events WHERE id=?", id)

	var event models.Event
	var startTime, endTime, lastUpdated string

	err = row.Scan(&event.ID, &event.AgendaID, &event.UID, &event.Title, &event.Description, &event.Location, &startTime, &endTime, &lastUpdated)
	if err != nil {
		return nil, err
	}

	// Parse datetime strings to time.Time
	event.StartTime, err = time.Parse("2006-01-02 15:04:05", startTime)
	if err != nil {
		event.StartTime, err = time.Parse(time.RFC3339, startTime)
		if err != nil {
			return nil, err
		}
	}

	event.EndTime, err = time.Parse("2006-01-02 15:04:05", endTime)
	if err != nil {
		event.EndTime, err = time.Parse(time.RFC3339, endTime)
		if err != nil {
			return nil, err
		}
	}

	event.LastUpdated, err = time.Parse("2006-01-02 15:04:05", lastUpdated)
	if err != nil {
		event.LastUpdated, err = time.Parse(time.RFC3339, lastUpdated)
		if err != nil {
			return nil, err
		}
	}

	return &event, nil
}

// GetEventsByAgendaId retrieves all events for a specific agenda
func GetEventsByAgendaId(agendaId string) ([]models.Event, error) {
	db, err := helpers.OpenDB()
	if err != nil {
		return nil, err
	}
	defer helpers.CloseDB(db)

	rows, err := db.Query("SELECT id, agenda_id, uid, title, description, location, start_time, end_time, last_updated FROM events WHERE agenda_id=?", agendaId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// parsing events in object slice
	eventsList := []models.Event{}
	for rows.Next() {
		var event models.Event
		var startTime, endTime, lastUpdated string

		err = rows.Scan(&event.ID, &event.AgendaID, &event.UID, &event.Title, &event.Description, &event.Location, &startTime, &endTime, &lastUpdated)
		if err != nil {
			return nil, err
		}

		// Parse datetime strings to time.Time
		event.StartTime, err = time.Parse("2006-01-02 15:04:05", startTime)
		if err != nil {
			event.StartTime, err = time.Parse(time.RFC3339, startTime)
			if err != nil {
				return nil, err
			}
		}

		event.EndTime, err = time.Parse("2006-01-02 15:04:05", endTime)
		if err != nil {
			event.EndTime, err = time.Parse(time.RFC3339, endTime)
			if err != nil {
				return nil, err
			}
		}

		event.LastUpdated, err = time.Parse("2006-01-02 15:04:05", lastUpdated)
		if err != nil {
			event.LastUpdated, err = time.Parse(time.RFC3339, lastUpdated)
			if err != nil {
				return nil, err
			}
		}

		eventsList = append(eventsList, event)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return eventsList, nil
}

// GetEventByUID retrieves an event by its UID
func GetEventByUID(uid string) (*models.Event, error) {
	db, err := helpers.OpenDB()
	if err != nil {
		return nil, err
	}
	defer helpers.CloseDB(db)

	row := db.QueryRow("SELECT id, agenda_id, uid, title, description, location, start_time, end_time, last_updated FROM events WHERE uid=?", uid)

	var event models.Event
	var startTime, endTime, lastUpdated string

	err = row.Scan(&event.ID, &event.AgendaID, &event.UID, &event.Title, &event.Description, &event.Location, &startTime, &endTime, &lastUpdated)
	if err != nil {
		return nil, err
	}

	// Parse datetime strings to time.Time
	event.StartTime, err = time.Parse("2006-01-02 15:04:05", startTime)
	if err != nil {
		event.StartTime, err = time.Parse(time.RFC3339, startTime)
		if err != nil {
			return nil, err
		}
	}

	event.EndTime, err = time.Parse("2006-01-02 15:04:05", endTime)
	if err != nil {
		event.EndTime, err = time.Parse(time.RFC3339, endTime)
		if err != nil {
			return nil, err
		}
	}

	event.LastUpdated, err = time.Parse("2006-01-02 15:04:05", lastUpdated)
	if err != nil {
		event.LastUpdated, err = time.Parse(time.RFC3339, lastUpdated)
		if err != nil {
			return nil, err
		}
	}

	return &event, nil
}

// CreateEvent crée un nouvel événement dans la base de données
func CreateEvent(event *models.Event) error {
	db, err := helpers.OpenDB()
	if err != nil {
		return err
	}
	defer helpers.CloseDB(db)

	_, err = db.Exec(
		"INSERT INTO events (id, agenda_id, uid, title, description, location, start_time, end_time, last_updated) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		event.ID,
		event.AgendaID,
		event.UID,
		event.Title,
		event.Description,
		event.Location,
		event.StartTime.Format("2006-01-02 15:04:05"),
		event.EndTime.Format("2006-01-02 15:04:05"),
		event.LastUpdated.Format("2006-01-02 15:04:05"),
	)
	return err
}

// UpdateEvent met à jour un événement existant dans la base de données
func UpdateEvent(event *models.Event) error {
	db, err := helpers.OpenDB()
	if err != nil {
		return err
	}
	defer helpers.CloseDB(db)

	_, err = db.Exec(
		"UPDATE events SET title=?, description=?, location=?, start_time=?, end_time=?, last_updated=? WHERE id=?",
		event.Title,
		event.Description,
		event.Location,
		event.StartTime.Format("2006-01-02 15:04:05"),
		event.EndTime.Format("2006-01-02 15:04:05"),
		event.LastUpdated.Format("2006-01-02 15:04:05"),
		event.ID,
	)
	return err
}
