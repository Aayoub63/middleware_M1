package alerts

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/sirupsen/logrus"

	"middleware/config/internal/helpers"
	"middleware/config/internal/models"
	alertsService "middleware/config/internal/services/alerts"
)

// PostAlerts
// @Tags         alerts
// @Summary      Post alerts.
// @Description  Post alerts.
// @Param        alert body models.Alert true "Alert info"
// @Success      201            {object}  models.Alert
// @Failure      400             "Invalid input"
// @Failure      500             "Something went wrong"
// @Router       /alerts [post]
func PostAlerts(w http.ResponseWriter, r *http.Request) {
	var newAlert models.Alert

	err := json.NewDecoder(r.Body).Decode(&newAlert)
	if err != nil {
		logrus.Errorf("error decoding JSON: %s", err.Error())
		w.WriteHeader(http.StatusBadRequest)
		body, _ := json.Marshal(models.ErrorGeneric{Message: "Invalid JSON format"})
		_, _ = w.Write(body)
		return
	}

	// Validation des champs obligatoires
	if !helpers.ValidateRequired(newAlert.Email) {
		logrus.Warnf("Validation error: email is required")
		w.WriteHeader(http.StatusBadRequest)
		body, _ := json.Marshal(models.ErrorGeneric{Message: "email is required"})
		_, _ = w.Write(body)
		return
	}

	if !helpers.ValidateEmailDomain(newAlert.Email) {
		logrus.Warnf("Validation error: email must be a uca.fr address")
		w.WriteHeader(http.StatusBadRequest)
		body, _ := json.Marshal(models.ErrorGeneric{Message: "email must be a uca.fr address"})
		_, _ = w.Write(body)
		return
	}

	if !helpers.ValidateRequired(newAlert.AgendaID) {
		logrus.Warnf("Validation error: agenda_id is required")
		w.WriteHeader(http.StatusBadRequest)
		body, _ := json.Marshal(models.ErrorGeneric{Message: "agenda_id is required"})
		_, _ = w.Write(body)
		return
	}

	if !helpers.ValidateRequired(newAlert.Type) {
		logrus.Warnf("Validation error: type is required")
		w.WriteHeader(http.StatusBadRequest)
		body, _ := json.Marshal(models.ErrorGeneric{Message: "type is required"})
		_, _ = w.Write(body)
		return
	}

	err = alertsService.PostAlerts(&newAlert)
	if err != nil {
		logrus.Errorf("error creating alert: %s", err.Error())
		// Check for specific error types
		if _, isGeneric := err.(*models.ErrorGeneric); isGeneric {
			w.WriteHeader(http.StatusInternalServerError)
			body, _ := json.Marshal(err)
			_, _ = w.Write(body)
		} else {
			w.WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	// Vérifier que l'ID a été généré
	if newAlert.ID == "" {
		logrus.Errorf("error: alert ID is empty after creation")
		w.WriteHeader(http.StatusInternalServerError)
		body, _ := json.Marshal(models.ErrorGeneric{Message: "Failed to generate alert ID"})
		_, _ = w.Write(body)
		return
	}

	location := fmt.Sprintf("/alerts/%s", newAlert.ID)
	w.Header().Set("Location", location)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	body, err := json.Marshal(newAlert)
	if err != nil {
		logrus.Errorf("error marshaling alert: %s", err.Error())
		return
	}
	if _, err := w.Write(body); err != nil {
		logrus.Errorf("error writing response: %s", err.Error())
	}
}
