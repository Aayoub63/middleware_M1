package alerts

import (
	"database/sql"

	"github.com/gofrs/uuid"

	"middleware/config/internal/helpers"
	"middleware/config/internal/models"
)

// GetAllAlerts retrieves all alerts from the database
func GetAllAlerts() ([]models.Alert, error) {
	db, err := helpers.OpenDB()
	if err != nil {
		return nil, err
	}
	defer helpers.CloseDB(db)

	rows, err := db.Query("SELECT id, email, agenda_id, type, enabled FROM alerts")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// parsing alerts in object slice
	alerts := []models.Alert{}
	for rows.Next() {
		var alert models.Alert
		err = rows.Scan(&alert.ID, &alert.Email, &alert.AgendaID, &alert.Type, &alert.Enabled)
		if err != nil {
			return nil, err
		}
		alerts = append(alerts, alert)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return alerts, nil
}

// GetAlertById retrieves an alert by its ID
func GetAlertById(id string) (*models.Alert, error) {
	db, err := helpers.OpenDB()
	if err != nil {
		return nil, err
	}
	defer helpers.CloseDB(db)

	row := db.QueryRow("SELECT id, email, agenda_id, type, enabled FROM alerts WHERE id=?", id)

	var alert models.Alert
	err = row.Scan(&alert.ID, &alert.Email, &alert.AgendaID, &alert.Type, &alert.Enabled)
	if err != nil {
		return nil, err
	}

	return &alert, nil
}

// GetAlertsByAgendaId retrieves all alerts for a specific agenda
func GetAlertsByAgendaId(agendaId string) ([]models.Alert, error) {
	db, err := helpers.OpenDB()
	if err != nil {
		return nil, err
	}
	defer helpers.CloseDB(db)

	rows, err := db.Query("SELECT id, email, agenda_id, type, enabled FROM alerts WHERE agenda_id=?", agendaId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// parsing alerts in object slice
	alerts := []models.Alert{}
	for rows.Next() {
		var alert models.Alert
		err = rows.Scan(&alert.ID, &alert.Email, &alert.AgendaID, &alert.Type, &alert.Enabled)
		if err != nil {
			return nil, err
		}
		alerts = append(alerts, alert)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return alerts, nil
}

// CreateAlert creates a new alert in the database
func CreateAlert(alert *models.Alert) error {
	db, err := helpers.OpenDB()
	if err != nil {
		return err
	}
	defer helpers.CloseDB(db)

	// Générer un nouvel ID si non fourni
	if alert.ID == "" {
		newID, err := uuid.NewV4()
		if err != nil {
			return err
		}
		alert.ID = newID.String()
	}

	// Exécution de la requête d'insertion
	_, err = db.Exec("INSERT INTO alerts (id, email, agenda_id, type, enabled) VALUES (?, ?, ?, ?, ?)",
		alert.ID, alert.Email, alert.AgendaID, alert.Type, alert.Enabled)

	if err != nil {
		return err
	}

	return nil
}

// UpdateAlert updates an existing alert in the database
func UpdateAlert(id string, alert models.Alert) error {
	db, err := helpers.OpenDB()
	if err != nil {
		return err
	}
	defer helpers.CloseDB(db)

	// Exécution de la mise à jour
	result, err := db.Exec("UPDATE alerts SET email=?, agenda_id=?, type=?, enabled=? WHERE id=?",
		alert.Email, alert.AgendaID, alert.Type, alert.Enabled, id)

	if err != nil {
		return err
	}

	// Vérifier si une ligne a été affectée
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// DeleteAlert deletes an alert from the database
func DeleteAlert(id string) error {
	db, err := helpers.OpenDB()
	if err != nil {
		return err
	}
	defer helpers.CloseDB(db)

	result, err := db.Exec("DELETE FROM alerts WHERE id=?", id)

	if err != nil {
		return err
	}

	// Vérifier si une ligne a été affectée
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
