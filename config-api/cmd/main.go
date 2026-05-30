package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
	httpSwagger "github.com/swaggo/http-swagger"

	"middleware/config/api"
	"middleware/config/internal/controllers/agendas"
	"middleware/config/internal/controllers/alerts"
	"middleware/config/internal/helpers"

	_ "middleware/config/internal/models"
)

func main() {
	// Configurer les logs avec préfixe service
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
	logrus.SetLevel(logrus.InfoLevel)

	r := chi.NewRouter()

	r.Route("/agendas", func(r chi.Router) { // route /agendas
		r.Get("/", agendas.GetAgendas)        // GET /agendas
		r.Post("/", agendas.PostAgendas)      // POST /agendas
		r.Route("/{id}", func(r chi.Router) { // route /agendas/{id}
			r.Use(agendas.Context)              // Use Context method to get agenda ID
			r.Get("/", agendas.GetAgendaById)   // GET /agendas/{id}
			r.Put("/", agendas.PutAgenda)       // PUT /agendas/{id}
			r.Delete("/", agendas.DeleteAgenda) // DELETE /agendas/{id}
		})
		r.Route("/ucaid/{uca_id}", func(r chi.Router) { // route /agendas/ucaid/{uca_id}
			r.Use(agendas.UCAIdContext)          // Use Context method to get UCA ID
			r.Get("/", agendas.GetAgendaByUCAId) // GET /agendas/ucaid/{uca_id}
		})
	})

	r.Route("/alerts", func(r chi.Router) { // route /alerts
		r.Get("/", alerts.GetAlerts)          // GET /alerts
		r.Post("/", alerts.PostAlerts)        // POST /alerts
		r.Route("/{id}", func(r chi.Router) { // route /alerts/{id}
			r.Use(alerts.Context)             // Use Context method to get alert ID
			r.Get("/", alerts.GetAlertById)   // GET /alerts/{id}
			r.Put("/", alerts.PutAlert)       // PUT /alerts/{id}
			r.Delete("/", alerts.DeleteAlert) // DELETE /alerts/{id}
		})
		r.Route("/agenda/{agenda_id}", func(r chi.Router) { // route /alerts/agenda/{agenda_id}
			r.Use(alerts.AgendaContext)            // Use AgendaContext method to get agenda ID
			r.Get("/", alerts.GetAlertsByAgendaId) // GET /alerts/agenda/{agenda_id}
		})
	})

	// Swagger UI
	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("http://localhost:8082/swagger/doc.json"),
	))

	// Swagger JSON endpoint
	r.Get("/swagger/doc.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(api.SwaggerInfo.ReadDoc()))
	})

	logrus.Info("[Config-API] Web server started. Now listening on *:8082")
	logrus.Info("[Config-API] Swagger UI available at http://localhost:8082/swagger/index.html")
	logrus.Fatalln(http.ListenAndServe(":8082", r))
}

func init() {
	db, err := helpers.OpenDB()
	if err != nil {
		logrus.Fatalf("error while opening database : %s", err.Error())
	}
	schemes := []string{
		`CREATE TABLE IF NOT EXISTS agendas (
			id VARCHAR(255) PRIMARY KEY NOT NULL UNIQUE,
			name VARCHAR(255) NOT NULL,
			group_name VARCHAR(255) NOT NULL,
			uca_id VARCHAR(255) NOT NULL,
			enabled BOOLEAN NOT NULL DEFAULT 1
		);`,
		`CREATE TABLE IF NOT EXISTS alerts (
			id VARCHAR(255) PRIMARY KEY NOT NULL UNIQUE,
			email VARCHAR(255) NOT NULL,
			agenda_id VARCHAR(255) NOT NULL,
			type VARCHAR(255) NOT NULL,
			enabled BOOLEAN NOT NULL DEFAULT 1
		);`,
	}
	for _, scheme := range schemes {
		if _, err := db.Exec(scheme); err != nil {
			logrus.Fatalln("Could not generate table ! Error was : " + err.Error())
		}
	}
	helpers.CloseDB(db)
}
