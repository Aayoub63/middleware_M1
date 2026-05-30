package main

import (
	"github.com/sirupsen/logrus"

	"middleware/alerter/internal/consumers/alerter_consumers"
	"middleware/alerter/internal/helpers"
)

func main() {
	// Configurer les logs avec préfixe service
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
	logrus.SetLevel(logrus.InfoLevel)

	// Initialiser NATS
	if err := helpers.InitNATS(); err != nil {
		logrus.Fatalf("[Alerter] Erreur lors de l'initialisation de NATS: %v", err)
	}
	defer helpers.CloseNATS()

	// Lancer le consumer
	runMyConsumer()
}

func runMyConsumer() {
	consumer, err := alerter_consumers.EventConsumer()
	if err != nil {
		logrus.Fatalf("[Alerter] Erreur lors de la creation du consumer: %v", err)
	}

	if err := alerter_consumers.Consume(*consumer); err != nil {
		logrus.Fatalf("[Alerter] Erreur lors de la consommation: %v", err)
	}
}
