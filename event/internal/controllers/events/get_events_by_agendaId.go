package events

import (
	"encoding/json"
	"net/http"

	"timetable-alerter/event/internal/helpers"
	"timetable-alerter/event/internal/services/events"
)

// GetEventsByAgendaId
// @Tags         events
// @Summary      Get events by agenda ID.
// @Description  Get events by agenda ID.
// @Param        agenda_id      path      string  true  "Agenda ID"
// @Success      200            {array}   models.Event
// @Failure      422            "Cannot parse id"
// @Failure      500            "Something went wrong"
// @Router       /events/agenda/{agenda_id} [get]
func GetEventsByAgendaId(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	agendaId, _ := ctx.Value("agendaId").(string)

	events, err := events.GetEventsByAgendaId(agendaId)
	if err != nil {
		body, status := helpers.RespondError(err)
		w.WriteHeader(status)
		if body != nil {
			_, _ = w.Write(body)
		}
		return
	}

	w.WriteHeader(http.StatusOK)
	body, _ := json.Marshal(events)
	_, _ = w.Write(body)
	return
}