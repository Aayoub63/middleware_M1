package main

import (
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sirupsen/logrus"

	"middleware/scheduler/internal/config"
	"middleware/scheduler/internal/ical"
	"middleware/scheduler/internal/nats"
)

func main() {
	// Configurer les logs avec préfixe service
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
	logrus.SetLevel(logrus.InfoLevel)

	logrus.Info("[Scheduler] Démarrage du Scheduler...")

	// Connexion à NATS
	publisher, err := nats.NewPublisher()
	if err != nil {
		logrus.Fatalf("[Scheduler] Impossible de se connecter à NATS: %v", err)
	}
	defer publisher.Close()

	// Fonction pour récupérer et publier les événements
	run := func() {
		logrus.Info("[Scheduler] Récupération des agendas activés...")

		// Récupérer les agendas activés depuis l'API Config
		agendas, err := config.GetEnabledAgendas()
		if err != nil {
			logrus.Errorf("[Scheduler] Erreur lors de la récupération des agendas: %v", err)
			return
		}

		if len(agendas) == 0 {
			logrus.Warn("[Scheduler] Aucun agenda activé trouvé")
			return
		}

		logrus.Infof("[Scheduler] Trouvé %d agenda(s) activé(s)", len(agendas))

		// Pour chaque agenda, récupérer et parser le iCal
		for _, agenda := range agendas {
			logrus.Infof("[Scheduler] Traitement de l'agenda: %s (UCA ID: %s)", agenda.Name, agenda.UCAID)

			// Construire l'URL iCal
			icalURL := ical.BuildCalendarURL(agenda.UCAID)
			logrus.Debugf("[Scheduler] URL iCal: %s", icalURL)

			// Récupérer le contenu iCal
			icalContent, err := ical.FetchCalendar(icalURL)
			if err != nil {
				logrus.Errorf("[Scheduler] Erreur lors de la récupération du calendrier pour %s: %v", agenda.Name, err)
				continue
			}

			// Parser le iCal
			events, err := ical.ParseCalendar(icalContent, agenda.ID)
			if err != nil {
				logrus.Errorf("[Scheduler] Erreur lors du parsing du calendrier pour %s: %v", agenda.Name, err)
				continue
			}

			logrus.Infof("[Scheduler] Parsé %d événement(s) pour l'agenda %s", len(events), agenda.Name)

			// Publier chaque événement sur NATS
			for _, event := range events {
				if err := publisher.PublishEvent(event); err != nil {
					logrus.Errorf("[Scheduler] Erreur lors de la publication de l'événement %s: %v", event.Title, err)
					continue
				}
			}

			logrus.Infof("[Scheduler] Tous les événements de l'agenda %s ont été publiés", agenda.Name)
		}

		logrus.Info("[Scheduler] Cycle de récupération terminé")
	}

	// Exécuter une première fois immédiatement
	run()

	// Configurer l'exécution périodique (toutes les heures)
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	// Gérer les signaux pour arrêter proprement
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	logrus.Info("[Scheduler] Scheduler démarré. Exécution périodique toutes les heures. Appuyez sur Ctrl+C pour arrêter.")

	// Boucle principale
	for {
		select {
		case <-ticker.C:
			run()
		case <-sigChan:
			logrus.Info("[Scheduler] Signal d'arrêt reçu, arrêt du scheduler...")
			return
		}
	}
}
