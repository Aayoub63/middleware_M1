package agendas

import (
	"database/sql"

	"github.com/gofrs/uuid"

	"middleware/config/internal/helpers"
	"middleware/config/internal/models"
)

// GetAllAgendas retrieves all agendas from the database
func GetAllAgendas() ([]models.Agenda, error) {
	db, err := helpers.OpenDB()
	if err != nil {
		return nil, err
	}
	defer helpers.CloseDB(db)

	rows, err := db.Query("SELECT id, name, group_name, uca_id, enabled FROM agendas")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// parsing agendas in object slice
	agendas := []models.Agenda{}
	for rows.Next() {
		var agenda models.Agenda
		err = rows.Scan(&agenda.ID, &agenda.Name, &agenda.Group, &agenda.UCAID, &agenda.Enabled)
		if err != nil {
			return nil, err
		}
		agendas = append(agendas, agenda)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return agendas, nil
}

// GetAgendaById retrieves an agenda by its ID
func GetAgendaById(id string) (*models.Agenda, error) {
	db, err := helpers.OpenDB()
	if err != nil {
		return nil, err
	}
	defer helpers.CloseDB(db)

	row := db.QueryRow("SELECT id, name, group_name, uca_id, enabled FROM agendas WHERE id=?", id)

	var agenda models.Agenda
	err = row.Scan(&agenda.ID, &agenda.Name, &agenda.Group, &agenda.UCAID, &agenda.Enabled)
	if err != nil {
		return nil, err
	}

	return &agenda, nil
}

// GetAgendaByUCAID retrieves an agenda by its UCA ID
func GetAgendaByUCAID(ucaId string) (*models.Agenda, error) {
	db, err := helpers.OpenDB()
	if err != nil {
		return nil, err
	}
	defer helpers.CloseDB(db)

	row := db.QueryRow("SELECT id, name, group_name, uca_id, enabled FROM agendas WHERE uca_id=?", ucaId)

	var agenda models.Agenda
	err = row.Scan(&agenda.ID, &agenda.Name, &agenda.Group, &agenda.UCAID, &agenda.Enabled)
	if err != nil {
		return nil, err
	}

	return &agenda, nil
}

// CreateAgenda creates a new agenda in the database
func CreateAgenda(agenda *models.Agenda) error {
	db, err := helpers.OpenDB()
	if err != nil {
		return err
	}
	defer helpers.CloseDB(db)

	// Générer un nouvel ID si non fourni
	if agenda.ID == "" {
		newID, err := uuid.NewV4()
		if err != nil {
			return err
		}
		agenda.ID = newID.String()
	}

	// Exécution de la requête d'insertion
	_, err = db.Exec("INSERT INTO agendas (id, name, group_name, uca_id, enabled) VALUES (?, ?, ?, ?, ?)",
		agenda.ID, agenda.Name, agenda.Group, agenda.UCAID, agenda.Enabled)

	if err != nil {
		return err
	}

	return nil
}

// UpdateAgenda updates an existing agenda in the database
func UpdateAgenda(id string, agenda models.Agenda) error {
	db, err := helpers.OpenDB()
	if err != nil {
		return err
	}
	defer helpers.CloseDB(db)

	// Exécution de la mise à jour
	result, err := db.Exec("UPDATE agendas SET name=?, group_name=?, uca_id=?, enabled=? WHERE id=?",
		agenda.Name, agenda.Group, agenda.UCAID, agenda.Enabled, id)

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

// DeleteAgenda deletes an agenda from the database
func DeleteAgenda(id string) error {
	db, err := helpers.OpenDB()
	if err != nil {
		return err
	}
	defer helpers.CloseDB(db)

	result, err := db.Exec("DELETE FROM agendas WHERE id=?", id)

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
