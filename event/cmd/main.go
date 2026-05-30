package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
	httpSwagger "github.com/swaggo/http-swagger"

	"timetable-alerter/event/api"
	"timetable-alerter/event/internal/consumers/events_consumers"
	"timetable-alerter/event/internal/controllers/events"
	"timetable-alerter/event/internal/helpers"

	_ "timetable-alerter/event/internal/models"
)

func main() {
	// Configurer les logs avec préfixe service
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
	logrus.SetLevel(logrus.InfoLevel)

	// Initialiser NATS
	if err := helpers.InitNATS(); err != nil {
		logrus.Fatalf("[Timetable-API] Erreur lors de l'initialisation de NATS: %v", err)
	}
	defer helpers.CloseNATS()

	// Lancer le consumer en goroutine
	go runMyConsumer()

	// Lancer le serveur HTTP
	runMyServer()
}

func runMyConsumer() {
	consumer, err := events_consumers.EventConsumer()
	if err != nil {
		logrus.Warnf("Erreur lors de la creation du consumer: %v", err)
		return
	}

	if err := events_consumers.Consume(*consumer); err != nil {
		logrus.Warnf("Erreur lors de la consommation: %v", err)
	}
}

func runMyServer() {
	r := chi.NewRouter()

	r.Route("/events", func(r chi.Router) {
		r.Get("/", events.GetEvents)
		r.Route("/{id}", func(r chi.Router) {
			r.Use(events.Context)
			r.Get("/", events.GetEventById)
		})
		r.Route("/agenda/{agenda_id}", func(r chi.Router) {
			r.Use(events.AgendaContext)
			r.Get("/", events.GetEventsByAgendaId)
		})
	})

	// Swagger UI
	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("http://localhost:8083/swagger/doc.json"),
	))

	// Swagger JSON endpoint
	r.Get("/swagger/doc.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(api.SwaggerInfo.ReadDoc()))
	})

	logrus.Info("[Timetable-API] Web server started. Now listening on *:8083")
	logrus.Info("[Timetable-API] Swagger UI available at http://localhost:8083/swagger/index.html")
	logrus.Fatalln(http.ListenAndServe(":8083", r))
}

func init() {
	db, err := helpers.OpenDB()
	if err != nil {
		logrus.Fatalf("error while opening database : %s", err.Error())
	}
	schemes := []string{
		`CREATE TABLE IF NOT EXISTS events (
			id VARCHAR(255) PRIMARY KEY NOT NULL UNIQUE,
			agenda_id VARCHAR(255) NOT NULL,
			uid VARCHAR(255) NOT NULL,
			title VARCHAR(255) NOT NULL,
			description TEXT,
			location VARCHAR(255),
			start_time DATETIME NOT NULL,
			end_time DATETIME NOT NULL,
			last_updated DATETIME NOT NULL
		);`,
	}
	for _, scheme := range schemes {
		if _, err := db.Exec(scheme); err != nil {
			logrus.Fatalln("Could not generate table ! Error was : " + err.Error())
		}
	}
	helpers.CloseDB(db)
}
