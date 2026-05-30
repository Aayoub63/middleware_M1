package alerts

import (
	"encoding/json"
	"net/http"

	"github.com/sirupsen/logrus"

	"middleware/config/internal/models"
	alertsService "middleware/config/internal/services/alerts"
)

// DeleteAlert
// @Tags         alerts
// @Summary      Delete alert.
// @Description  Delete alert.
// @Param        id           	path      string  true  "Alert ID"
// @Success      204
// @Failure      404            "Alert not found"
// @Failure      500             "Something went wrong"
// @Router       /alerts/{id} [delete]
func DeleteAlert(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, _ := ctx.Value("alertId").(string)

	err := alertsService.DeleteAlert(id)
	if err != nil {
		logrus.Errorf("Error deleting alert: %s", err.Error())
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

	w.WriteHeader(http.StatusNoContent)
}
