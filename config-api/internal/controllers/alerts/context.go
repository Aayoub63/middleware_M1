package alerts

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// Context middleware to extract alert ID from URL parameter
func Context(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		alertId := chi.URLParam(r, "id")
		if alertId == "" {
			http.Error(w, "id cannot be empty", http.StatusBadRequest)
			return
		}

		ctx := context.WithValue(r.Context(), "alertId", alertId)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
