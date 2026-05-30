package alerts

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/sirupsen/logrus"

	"middleware/config/internal/models"
	repository "middleware/config/internal/repositories/alerts"
)

func GetAllAlerts() ([]models.Alert, error) {
	var err error
	// calling repository
	alerts, err := repository.GetAllAlerts()
	// managing errors
	if err != nil {
		logrus.Errorf("error retrieving alerts : %s", err.Error())
		return nil, &models.ErrorGeneric{
			Message: "Something went wrong while retrieving alerts",
		}
	}

	return alerts, nil
}

func GetAlertById(id string) (*models.Alert, error) {
	alert, err := repository.GetAlertById(id)
	if err != nil {
		if err.Error() == sql.ErrNoRows.Error() {
			return nil, &models.ErrorNotFound{
				Message: "alert not found",
			}
		}
		logrus.Errorf("error retrieving alert %s : %s", id, err.Error())
		return nil, &models.ErrorGeneric{
			Message: fmt.Sprintf("Something went wrong while retrieving alert %s", id),
		}
	}

	return alert, err
}

func GetAlertsByAgendaId(agendaId string) ([]models.Alert, error) {
	alerts, err := repository.GetAlertsByAgendaId(agendaId)
	if err != nil {
		logrus.Errorf("error retrieving alerts for agenda %s : %s", agendaId, err.Error())
		return nil, &models.ErrorGeneric{
			Message: fmt.Sprintf("Something went wrong while retrieving alerts for agenda %s", agendaId),
		}
	}

	return alerts, nil
}

func PostAlerts(alert *models.Alert) error {
	err := repository.CreateAlert(alert)
	if err != nil {
		logrus.Errorf("error creating alert : %s", err.Error())
		return &models.ErrorGeneric{
			Message: "Something went wrong while creating alert",
		}
	}

	return nil
}

func PutAlert(id string, alert models.Alert) error {
	err := repository.UpdateAlert(id, alert)
	if err != nil {
		if err == sql.ErrNoRows || errors.Is(err, sql.ErrNoRows) {
			return &models.ErrorNotFound{
				Message: "alert not found",
			}
		}
		logrus.Errorf("error updating alert %s : %s", id, err.Error())
		return &models.ErrorGeneric{
			Message: fmt.Sprintf("Something went wrong while updating alert %s", id),
		}
	}

	return nil
}

func DeleteAlert(id string) error {
	err := repository.DeleteAlert(id)
	if err != nil {
		if err == sql.ErrNoRows || errors.Is(err, sql.ErrNoRows) {
			return &models.ErrorNotFound{
				Message: "alert not found",
			}
		}
		logrus.Errorf("error deleting alert %s : %s", id, err.Error())
		return &models.ErrorGeneric{
			Message: fmt.Sprintf("Something went wrong while deleting alert %s", id),
		}
	}

	return nil
}
