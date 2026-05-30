package agendas

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/sirupsen/logrus"

	"middleware/config/internal/helpers"
	"middleware/config/internal/models"
	"middleware/config/internal/services/agendas"
)

// PostAgendas
// @Tags         agendas
// @Summary      Post agendas.
// @Description  Post agendas.
// @Param        agenda body models.Agenda true "Agenda info"
// @Success      201            {object}  models.Agenda
// @Failure      400             "Invalid input"
// @Failure      500             "Something went wrong"
// @Router       /agendas [post]
func PostAgendas(w http.ResponseWriter, r *http.Request) {
	var newAgenda models.Agenda

	err := json.NewDecoder(r.Body).Decode(&newAgenda)
	if err != nil {
		logrus.Errorf("error decoding JSON: %s", err.Error())
		w.WriteHeader(http.StatusBadRequest)
		body, _ := json.Marshal(models.ErrorGeneric{Message: "Invalid JSON format"})
		_, _ = w.Write(body)
		return
	}

	// Validation des champs obligatoires
	if !helpers.ValidateRequired(newAgenda.Name) {
		logrus.Warnf("Validation error: name is required")
		w.WriteHeader(http.StatusBadRequest)
		body, _ := json.Marshal(models.ErrorGeneric{Message: "name is required"})
		_, _ = w.Write(body)
		return
	}

	if !helpers.ValidateRequired(newAgenda.Group) {
		logrus.Warnf("Validation error: group is required")
		w.WriteHeader(http.StatusBadRequest)
		body, _ := json.Marshal(models.ErrorGeneric{Message: "group is required"})
		_, _ = w.Write(body)
		return
	}

	if !helpers.ValidateRequired(newAgenda.UCAID) {
		logrus.Warnf("Validation error: uca_id is required")
		w.WriteHeader(http.StatusBadRequest)
		body, _ := json.Marshal(models.ErrorGeneric{Message: "uca_id is required"})
		_, _ = w.Write(body)
		return
	}

	err = agendas.PostAgendas(&newAgenda)
	if err != nil {
		logrus.Errorf("error creating agenda: %s", err.Error())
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
	if newAgenda.ID == "" {
		logrus.Errorf("error: agenda ID is empty after creation")
		w.WriteHeader(http.StatusInternalServerError)
		body, _ := json.Marshal(models.ErrorGeneric{Message: "Failed to generate agenda ID"})
		_, _ = w.Write(body)
		return
	}

	location := fmt.Sprintf("/agendas/%s", newAgenda.ID)
	w.Header().Set("Location", location)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	body, err := json.Marshal(newAgenda)
	if err != nil {
		logrus.Errorf("error marshaling agenda: %s", err.Error())
		return
	}
	if _, err := w.Write(body); err != nil {
		logrus.Errorf("error writing response: %s", err.Error())
	}
}
