package agendas

import (
	"encoding/json"
	"net/http"

	"github.com/sirupsen/logrus"

	"middleware/config/internal/helpers"
	"middleware/config/internal/models"
	"middleware/config/internal/services/agendas"
)

// PutAgenda
// @Tags         agendas
// @Summary      Put agenda.
// @Description  Put agenda.
// @Param        id           	path      string  true  "Agenda ID"
// @Success      200            {object}  models.Agenda
// @Failure      400             "Invalid input"
// @Failure      500             "Something went wrong"
// @Router       /agendas/{id} [put]
func PutAgenda(w http.ResponseWriter, r *http.Request) {
	var updatedAgenda models.Agenda

	ctx := r.Context()
	agendaId, _ := ctx.Value("agendaId").(string)

	err := json.NewDecoder(r.Body).Decode(&updatedAgenda)
	if err != nil {
		logrus.Errorf("error decoding JSON: %s", err.Error())
		w.WriteHeader(http.StatusBadRequest)
		body, _ := json.Marshal(models.ErrorGeneric{Message: "Invalid JSON format"})
		_, _ = w.Write(body)
		return
	}

	// Validation des champs obligatoires
	if !helpers.ValidateRequired(updatedAgenda.Name) {
		logrus.Warnf("Validation error: name is required")
		w.WriteHeader(http.StatusBadRequest)
		body, _ := json.Marshal(models.ErrorGeneric{Message: "name is required"})
		_, _ = w.Write(body)
		return
	}

	if !helpers.ValidateRequired(updatedAgenda.Group) {
		logrus.Warnf("Validation error: group is required")
		w.WriteHeader(http.StatusBadRequest)
		body, _ := json.Marshal(models.ErrorGeneric{Message: "group is required"})
		_, _ = w.Write(body)
		return
	}

	if !helpers.ValidateRequired(updatedAgenda.UCAID) {
		logrus.Warnf("Validation error: uca_id is required")
		w.WriteHeader(http.StatusBadRequest)
		body, _ := json.Marshal(models.ErrorGeneric{Message: "uca_id is required"})
		_, _ = w.Write(body)
		return
	}

	err = agendas.PutAgenda(agendaId, updatedAgenda)
	if err != nil {
		logrus.Errorf("error updating agenda: %s", err.Error())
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
}
