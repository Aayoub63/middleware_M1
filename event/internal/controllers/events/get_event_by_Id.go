package events

import (
	"encoding/json"
	"net/http"

	"timetable-alerter/event/internal/helpers"
	"timetable-alerter/event/internal/services/events"
)

// GetEventById
// @Tags         events
// @Summary      Get an event by ID.
// @Description  Get an event by ID.
// @Param        id           	path      string  true  "Event ID"
// @Success      200            {object}  models.Event
// @Failure      404            "Event not found"
// @Failure      500            "Something went wrong"
// @Router       /events/{id} [get]
func GetEventById(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	eventId, _ := ctx.Value("eventId").(string) // getting key set in context.go

	event, err := events.GetEventById(eventId)
	if err != nil {
		body, status := helpers.RespondError(err)
		w.WriteHeader(status)
		if body != nil {
			_, _ = w.Write(body)
		}
		return
	}

	w.WriteHeader(http.StatusOK)
	body, _ := json.Marshal(event)
	_, _ = w.Write(body)
	return
}
