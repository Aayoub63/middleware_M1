package events

import (
    "encoding/json"
    "net/http"

    "timetable-alerter/event/internal/helpers"
    "timetable-alerter/event/internal/services/events"
)

// GetEvents
// @Tags         events
// @Summary      Get all events.
// @Description  Get all events.
// @Success      200            {array}  models.Event
// @Failure      500             "Something went wrong"
// @Router       /events [get]
func GetEvents(w http.ResponseWriter, _ *http.Request) {
	// calling service
	events, err := events.GetAllEvents()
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
