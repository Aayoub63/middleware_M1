package agendas

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// Context middleware to extract agenda ID from URL parameter
func Context(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		agendaId := chi.URLParam(r, "id")
		if agendaId == "" {
			http.Error(w, "id cannot be empty", http.StatusBadRequest)
			return
		}

		ctx := context.WithValue(r.Context(), "agendaId", agendaId)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// UCAIdContext middleware to extract UCA ID from URL parameter
func UCAIdContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ucaId := chi.URLParam(r, "uca_id")
		if ucaId == "" {
			http.Error(w, "uca_id cannot be empty", http.StatusBadRequest)
			return
		}

		ctx := context.WithValue(r.Context(), "ucaId", ucaId)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
