package agendas

import (
	"encoding/json"
	"net/http"

	"github.com/sirupsen/logrus"

	"middleware/config/internal/models"
	"middleware/config/internal/services/agendas"
)

// DeleteAgenda
// @Tags         agendas
// @Summary      Delete agenda.
// @Description  Delete agenda.
// @Param        id           	path      string  true  "Agenda ID"
// @Success      204
// @Failure      404            "Agenda not found"
// @Failure      500             "Something went wrong"
// @Router       /agendas/{id} [delete]
func DeleteAgenda(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, _ := ctx.Value("agendaId").(string)

	err := agendas.DeleteAgenda(id)
	if err != nil {
		logrus.Errorf("Error deleting agenda: %s", err.Error())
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
