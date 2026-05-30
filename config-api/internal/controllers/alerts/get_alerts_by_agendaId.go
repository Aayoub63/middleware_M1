package alerts

import (
	"encoding/json"
	"net/http"

	"github.com/sirupsen/logrus"

	"middleware/config/internal/models"
	alertsService "middleware/config/internal/services/alerts"
)

// GetAlertsByAgendaId
// @Tags         alerts
// @Summary      Get alerts by agenda ID.
// @Description  Get alerts by agenda ID.
// @Param        agenda_id           	path      string  true  "Agenda ID"
// @Success      200            {array}  models.Alert
// @Failure      422            "Cannot parse agenda_id"
// @Failure      500            "Something went wrong"
// @Router       /alerts/agenda/{agenda_id} [get]
func GetAlertsByAgendaId(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	agendaId, _ := ctx.Value("agendaId").(string)

	alerts, err := alertsService.GetAlertsByAgendaId(agendaId)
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
	body, _ := json.Marshal(alerts)
	_, _ = w.Write(body)
}
