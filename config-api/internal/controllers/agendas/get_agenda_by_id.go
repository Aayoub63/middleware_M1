package agendas

import (
	"encoding/json"
	"net/http"

	"github.com/sirupsen/logrus"

	"middleware/config/internal/models"
	"middleware/config/internal/services/agendas"
)

// GetAgendaById
// @Tags         agendas
// @Summary      Get an agenda by id.
// @Description  Get an agenda by id.
// @Param        id           	path      string  true  "Agenda ID"
// @Success      200            {object}  models.Agenda
// @Failure      422            "Cannot parse id"
// @Failure      500            "Something went wrong"
// @Router       /agendas/{id} [get]
func GetAgendaById(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	agendaId, _ := ctx.Value("agendaId").(string)

	agenda, err := agendas.GetAgendaById(agendaId)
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
	body, _ := json.Marshal(agenda)
	_, _ = w.Write(body)
}
