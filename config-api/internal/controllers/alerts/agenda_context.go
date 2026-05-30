package alerts

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// AgendaContext middleware to extract agenda ID from URL parameter
func AgendaContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		agendaId := chi.URLParam(r, "agenda_id")
		if agendaId == "" {
			http.Error(w, "agenda_id cannot be empty", http.StatusBadRequest)
			return
		}

		ctx := context.WithValue(r.Context(), "agendaId", agendaId)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
