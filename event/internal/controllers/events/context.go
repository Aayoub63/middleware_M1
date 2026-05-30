package events

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

	"timetable-alerter/event/internal/helpers"
	"timetable-alerter/event/internal/models"
)

// Context middleware to extract event ID from URL parameter
func Context(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		eventId := chi.URLParam(r, "id")
		if eventId == "" {
			body, status := helpers.RespondError(&models.ErrorUnprocessableEntity{
				Message: "id cannot be empty"})
			w.WriteHeader(status)
			if body != nil {
				_, _ = w.Write(body)
			}
			return
		}

		ctx := context.WithValue(r.Context(), "eventId", eventId)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// AgendaContext middleware to extract agenda ID from URL parameter
func AgendaContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		agendaId := chi.URLParam(r, "agenda_id")
		if agendaId == "" {
			body, status := helpers.RespondError(&models.ErrorUnprocessableEntity{
				Message: "agenda_id cannot be empty"})
			w.WriteHeader(status)
			if body != nil {
				_, _ = w.Write(body)
			}
			return
		}

		ctx := context.WithValue(r.Context(), "agendaId", agendaId)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}