package events

import (
	"database/sql"
	"fmt"

	"github.com/sirupsen/logrus"

	"timetable-alerter/event/internal/models"
	repository "timetable-alerter/event/internal/repositories/events"
)

func GetAllEvents() ([]models.Event, error) {
	var err error
	// calling repository
	events, err := repository.GetAllEvents()
	// managing errors
	if err != nil {
		logrus.Errorf("error retrieving events : %s", err.Error())
		return nil, &models.ErrorGeneric{
			Message: "Something went wrong while retrieving events",
		}
	}

	return events, nil
}

func GetEventById(id string) (*models.Event, error) {
	event, err := repository.GetEventById(id)
	if err != nil {
		if err.Error() == sql.ErrNoRows.Error() {
			return nil, &models.ErrorNotFound{
				Message: "event not found",
			}
		}
		logrus.Errorf("error retrieving event %s : %s", id, err.Error())
		return nil, &models.ErrorGeneric{
			Message: fmt.Sprintf("Something went wrong while retrieving event %s", id),
		}
	}

	return event, nil
}

func GetEventsByAgendaId(agendaId string) ([]models.Event, error) {
	events, err := repository.GetEventsByAgendaId(agendaId)
	if err != nil {
		logrus.Errorf("error retrieving events for agenda %s : %s", agendaId, err.Error())
		return nil, &models.ErrorGeneric{
			Message: fmt.Sprintf("Something went wrong while retrieving events for agenda %s", agendaId),
		}
	}

	return events, nil
}
