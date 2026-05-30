package alerts

import (
	"encoding/json"
	"net/http"

	"github.com/sirupsen/logrus"

	"middleware/config/internal/helpers"
	"middleware/config/internal/models"
	alertsService "middleware/config/internal/services/alerts"
)

// PutAlert
// @Tags         alerts
// @Summary      Put alert.
// @Description  Put alert.
// @Param        id           	path      string  true  "Alert ID"
// @Param        alert body models.Alert true "Alert info"
// @Success      200            {object}  models.Alert
// @Failure      400             "Invalid input"
// @Failure      404             "Alert not found"
// @Failure      500             "Something went wrong"
// @Router       /alerts/{id} [put]
func PutAlert(w http.ResponseWriter, r *http.Request) {
	var updatedAlert models.Alert

	ctx := r.Context()
	alertId, _ := ctx.Value("alertId").(string)

	err := json.NewDecoder(r.Body).Decode(&updatedAlert)
	if err != nil {
		logrus.Errorf("error decoding JSON: %s", err.Error())
		w.WriteHeader(http.StatusBadRequest)
		body, _ := json.Marshal(models.ErrorGeneric{Message: "Invalid JSON format"})
		_, _ = w.Write(body)
		return
	}

	// Validation des champs obligatoires
	if !helpers.ValidateRequired(updatedAlert.Email) {
		logrus.Warnf("Validation error: email is required")
		w.WriteHeader(http.StatusBadRequest)
		body, _ := json.Marshal(models.ErrorGeneric{Message: "email is required"})
		_, _ = w.Write(body)
		return
	}

	if !helpers.ValidateEmailDomain(updatedAlert.Email) {
		logrus.Warnf("Validation error: email must be a uca.fr address")
		w.WriteHeader(http.StatusBadRequest)
		body, _ := json.Marshal(models.ErrorGeneric{Message: "email must be a uca.fr address"})
		_, _ = w.Write(body)
		return
	}

	if !helpers.ValidateRequired(updatedAlert.AgendaID) {
		logrus.Warnf("Validation error: agenda_id is required")
		w.WriteHeader(http.StatusBadRequest)
		body, _ := json.Marshal(models.ErrorGeneric{Message: "agenda_id is required"})
		_, _ = w.Write(body)
		return
	}

	if !helpers.ValidateRequired(updatedAlert.Type) {
		logrus.Warnf("Validation error: type is required")
		w.WriteHeader(http.StatusBadRequest)
		body, _ := json.Marshal(models.ErrorGeneric{Message: "type is required"})
		_, _ = w.Write(body)
		return
	}

	err = alertsService.PutAlert(alertId, updatedAlert)
	if err != nil {
		logrus.Errorf("error updating alert: %s", err.Error())
		// Check for specific error types
		if _, isNotFound := err.(*models.ErrorNotFound); isNotFound {
			w.WriteHeader(http.StatusNotFound)
			body, _ := json.Marshal(err)
			_, _ = w.Write(body)
		} else if _, isGeneric := err.(*models.ErrorGeneric); isGeneric {
			w.WriteHeader(http.StatusInternalServerError)
			body, _ := json.Marshal(err)
			_, _ = w.Write(body)
		} else {
			w.WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	// Récupérer l'alerte mise à jour pour la retourner
	alert, err := alertsService.GetAlertById(alertId)
	if err != nil {
		logrus.Errorf("error retrieving updated alert: %s", err.Error())
		w.WriteHeader(http.StatusOK)
		return
	}

	w.WriteHeader(http.StatusOK)
	body, _ := json.Marshal(alert)
	_, _ = w.Write(body)
}
