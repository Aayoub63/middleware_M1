package alerts

import (
	"encoding/json"
	"net/http"

	"github.com/sirupsen/logrus"

	"middleware/config/internal/models"
	alertsService "middleware/config/internal/services/alerts"
)

// GetAlertById
// @Tags         alerts
// @Summary      Get an alert by id.
// @Description  Get an alert by id.
// @Param        id           	path      string  true  "Alert ID"
// @Success      200            {object}  models.Alert
// @Failure      422            "Cannot parse id"
// @Failure      500            "Something went wrong"
// @Router       /alerts/{id} [get]
func GetAlertById(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	alertId, _ := ctx.Value("alertId").(string)

	alert, err := alertsService.GetAlertById(alertId)
	if err != nil {
		logrus.Errorf("error : %s", err.Error())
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

	w.WriteHeader(http.StatusOK)
	body, _ := json.Marshal(alert)
	_, _ = w.Write(body)
}
