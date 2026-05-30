package alerter_consumers

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/sirupsen/logrus"

	"middleware/alerter/internal/config"
	"middleware/alerter/internal/helpers"
	"middleware/alerter/internal/mail"
	"middleware/alerter/internal/models"
)

const StreamName = "TIMETABLE_MODIFICATIONS"
const ConsumerName = "alerter_consumer"
const TopicModifications = "timetable.modifications"

// EventConsumer crée ou récupère un consumer JetStream durable
func EventConsumer() (*jetstream.Consumer, error) {
	if helpers.NatsConn == nil {
		return nil, fmt.Errorf("connexion NATS non initialisee")
	}

	js, err := jetstream.New(helpers.NatsConn)
	if err != nil {
		return nil, fmt.Errorf("erreur lors de la creation du contexte JetStream: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Créer ou récupérer le stream
	stream, err := js.Stream(ctx, StreamName)
	if err != nil {
		// Si le stream n'existe pas, le créer
		stream, err = js.CreateStream(ctx, jetstream.StreamConfig{
			Name:     StreamName,
			Subjects: []string{TopicModifications},
		})
		if err != nil {
			return nil, fmt.Errorf("erreur lors de la creation du stream: %v", err)
		}
		logrus.Infof("Stream %s cree", StreamName)
	} else {
		logrus.Infof("Stream %s existe deja", StreamName)
	}

	// Récupérer ou créer le consumer durable
	consumer, err := stream.Consumer(ctx, ConsumerName)
	if err != nil {
		// Si le consumer n'existe pas, le créer
		consumer, err = stream.CreateConsumer(ctx, jetstream.ConsumerConfig{
			Durable:     ConsumerName,
			Name:        ConsumerName,
			Description: "Consumer pour les alertes",
		})
		if err != nil {
			return nil, fmt.Errorf("erreur lors de la creation du consumer: %v", err)
		}
		logrus.Infof("Consumer %s cree", ConsumerName)
	} else {
		logrus.Infof("Consumer %s existe deja", ConsumerName)
	}

	return &consumer, nil
}

// Consume consomme les messages et envoie les alertes
func Consume(consumer jetstream.Consumer) error {
	_, err := consumer.Consume(func(msg jetstream.Msg) {
		var modification models.EventModification

		if err := json.Unmarshal(msg.Data(), &modification); err != nil {
			logrus.Errorf("Erreur lors du parsing du message: %v", err)
			_ = msg.Nak()
			return
		}

		logrus.Infof("Modification recue: %s pour l'agenda %s", modification.ModificationType, modification.AgendaID)

		// Récupérer les alertes pour cet agenda
		alerts, err := config.GetAlertsByAgendaId(modification.AgendaID)
		if err != nil {
			logrus.Errorf("Erreur lors de la recuperation des alertes: %v", err)
			_ = msg.Nak()
			return
		}

		// Filtrer et envoyer les alertes
		sentCount := 0
		for _, alert := range alerts {
			if !alert.Enabled {
				continue
			}

			// Filtrer selon le type d'alerte
			if shouldSendAlert(alert, modification) {
				if err := mail.SendMail(alert.Email, modification); err != nil {
					logrus.Errorf("Erreur lors de l'envoi a %s: %v", alert.Email, err)
				} else {
					sentCount++
				}
			}
		}

		logrus.Infof("%d alerte(s) envoyee(s) pour la modification %s", sentCount, modification.ModificationType)

		// Acknowledger le message
		if err := msg.Ack(); err != nil {
			logrus.Errorf("Erreur lors de l'acknowledgment: %v", err)
		}
	})

	if err != nil {
		return fmt.Errorf("erreur lors de la consommation: %v", err)
	}

	logrus.Info("Consumer Alerter demarre, en attente de messages...")

	// Attendre indéfiniment (le consumer tourne en continu)
	// Le consumer sera arrêté quand le processus sera terminé
	select {}
}

// shouldSendAlert détermine si une alerte doit être envoyée
func shouldSendAlert(alert models.Alert, modification models.EventModification) bool {
	// Si l'alerte est pour "all", toujours envoyer
	if alert.Type == "all" {
		return true
	}

	// Filtrer selon le type de modification
	switch modification.ModificationType {
	case "NEW":
		return alert.Type == "new_course" || alert.Type == "all"
	case "LOCATION_CHANGED":
		return alert.Type == "room_change" || alert.Type == "all"
	case "TIME_CHANGED", "TITLE_CHANGED":
		return alert.Type == "all"
	default:
		return false
	}
}
