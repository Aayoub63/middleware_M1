package agendas

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/sirupsen/logrus"

	"middleware/config/internal/models"
	repository "middleware/config/internal/repositories/agendas"
)

func GetAllAgendas() ([]models.Agenda, error) {
	var err error
	// calling repository
	agendas, err := repository.GetAllAgendas()
	// managing errors
	if err != nil {
		logrus.Errorf("error retrieving agendas : %s", err.Error())
		return nil, &models.ErrorGeneric{
			Message: "Something went wrong while retrieving agendas",
		}
	}

	return agendas, nil
}

func GetAgendaById(id string) (*models.Agenda, error) {
	agenda, err := repository.GetAgendaById(id)
	if err != nil {
		if err.Error() == sql.ErrNoRows.Error() {
			return nil, &models.ErrorNotFound{
				Message: "agenda not found",
			}
		}
		logrus.Errorf("error retrieving agenda %s : %s", id, err.Error())
		return nil, &models.ErrorGeneric{
			Message: fmt.Sprintf("Something went wrong while retrieving agenda %s", id),
		}
	}

	return agenda, err
}

func GetAgendaByUCAId(ucaId string) (*models.Agenda, error) {
	agenda, err := repository.GetAgendaByUCAID(ucaId)
	if err != nil {
		if err.Error() == sql.ErrNoRows.Error() {
			return nil, &models.ErrorNotFound{
				Message: "agenda not found",
			}
		}
		logrus.Errorf("error retrieving agenda with UCA ID %s : %s", ucaId, err.Error())
		return nil, &models.ErrorGeneric{
			Message: fmt.Sprintf("Something went wrong while retrieving agenda with UCA ID %s", ucaId),
		}
	}

	return agenda, err
}

func PostAgendas(agenda *models.Agenda) error {
	err := repository.CreateAgenda(agenda)
	if err != nil {
		logrus.Errorf("error creating agenda : %s", err.Error())
		return &models.ErrorGeneric{
			Message: "Something went wrong while creating agenda",
		}
	}

	return nil
}

func PutAgenda(id string, agenda models.Agenda) error {
	err := repository.UpdateAgenda(id, agenda)
	if err != nil {
		if err == sql.ErrNoRows || errors.Is(err, sql.ErrNoRows) {
			return &models.ErrorNotFound{
				Message: "agenda not found",
			}
		}
		logrus.Errorf("error updating agenda %s : %s", id, err.Error())
		return &models.ErrorGeneric{
			Message: fmt.Sprintf("Something went wrong while updating agenda %s", id),
		}
	}

	return nil
}

func DeleteAgenda(id string) error {
	err := repository.DeleteAgenda(id)
	if err != nil {
		if err == sql.ErrNoRows || errors.Is(err, sql.ErrNoRows) {
			return &models.ErrorNotFound{
				Message: "agenda not found",
			}
		}
		logrus.Errorf("error deleting agenda %s : %s", id, err.Error())
		return &models.ErrorGeneric{
			Message: fmt.Sprintf("Something went wrong while deleting agenda %s", id),
		}
	}

	return nil
}
