package events_consumers

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/sirupsen/logrus"

	"timetable-alerter/event/internal/helpers"
	"timetable-alerter/event/internal/models"
	"timetable-alerter/event/internal/repositories/events"
)

const StreamName = "TIMETABLE_EVENTS"
const ConsumerName = "timetable_events_consumer"
const TopicEvents = "timetable.events"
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
			Subjects: []string{TopicEvents},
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
			Description: "Consumer pour les evenements du timetable",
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

// Consume consomme les messages du consumer et traite les événements
func Consume(consumer jetstream.Consumer) error {
	_, err := consumer.Consume(func(msg jetstream.Msg) {
		var event models.Event

		if err := json.Unmarshal(msg.Data(), &event); err != nil {
			logrus.Errorf("Erreur lors du parsing du message: %v", err)
			_ = msg.Nak()
			return
		}

		logrus.Debugf("Evenement recu: %s (UID: %s)", event.Title, event.UID)

		// Traiter l'événement (stockage et détection de modifications)
		modifications, err := processEvent(&event)
		if err != nil {
			logrus.Errorf("Erreur lors du traitement de l'evenement: %v", err)
			_ = msg.Nak()
			return
		}

		// Publier les modifications détectées
		if len(modifications) > 0 {
			if err := publishModifications(modifications); err != nil {
				logrus.Errorf("Erreur lors de la publication des modifications: %v", err)
			}
		}

		// Acknowledger le message
		if err := msg.Ack(); err != nil {
			logrus.Errorf("Erreur lors de l'acknowledgment: %v", err)
		}
	})

	if err != nil {
		return fmt.Errorf("erreur lors de la consommation: %v", err)
	}

	logrus.Info("Consumer demarre, en attente de messages...")

	// Attendre indéfiniment (le consumer tourne en continu)
	// Le consumer sera arrêté quand le processus sera terminé
	select {}
}

// processEvent traite un événement : stockage et détection de modifications
func processEvent(newEvent *models.Event) ([]models.EventModification, error) {
	var modifications []models.EventModification

	// Chercher un événement existant par UID
	existingEvent, err := events.GetEventByUID(newEvent.UID)
	if err != nil {
		// Si l'événement n'existe pas, c'est un nouvel événement
		if err == sql.ErrNoRows {
			// Vérifier si l'événement est dans le futur (pas un remplissage normal)
			if newEvent.StartTime.After(time.Now()) {
				// Créer l'événement
				if err := events.CreateEvent(newEvent); err != nil {
					return nil, fmt.Errorf("erreur lors de la creation de l'evenement: %v", err)
				}
				logrus.Infof("Nouvel evenement cree: %s", newEvent.Title)

				// Créer une modification de type "NEW"
				modification := models.EventModification{
					EventID:          newEvent.ID,
					AgendaID:         newEvent.AgendaID,
					ModificationType: "NEW",
					Event:            *newEvent,
					DetectedAt:       time.Now(),
				}
				modifications = append(modifications, modification)
			} else {
				// Événement dans le passé, juste le stocker sans alerte
				if err := events.CreateEvent(newEvent); err != nil {
					return nil, fmt.Errorf("erreur lors de la creation de l'evenement: %v", err)
				}
				logrus.Debugf("Evenement passe ajoute sans modification: %s", newEvent.Title)
			}
		} else {
			return nil, fmt.Errorf("erreur lors de la recherche de l'evenement: %v", err)
		}
	} else {
		// L'événement existe, utiliser l'ID existant
		newEvent.ID = existingEvent.ID

		// Vérifier les modifications
		mods := detectModifications(existingEvent, newEvent)
		if len(mods) > 0 {
			// Mettre à jour l'événement
			if err := events.UpdateEvent(newEvent); err != nil {
				return nil, fmt.Errorf("erreur lors de la mise a jour de l'evenement: %v", err)
			}
			logrus.Infof("Evenement modifie: %s", newEvent.Title)
			modifications = append(modifications, mods...)
		} else {
			// Pas de modification détectée, juste mettre à jour last_updated
			if err := events.UpdateEvent(newEvent); err != nil {
				return nil, fmt.Errorf("erreur lors de la mise a jour de l'evenement: %v", err)
			}
		}
	}

	return modifications, nil
}

// detectModifications détecte les modifications entre un événement existant et un nouveau
func detectModifications(oldEvent, newEvent *models.Event) []models.EventModification {
	var modifications []models.EventModification

	// Vérifier le changement de salle
	if oldEvent.Location != newEvent.Location {
		modification := models.EventModification{
			EventID:          newEvent.ID,
			AgendaID:         newEvent.AgendaID,
			ModificationType: "LOCATION_CHANGED",
			OldValue:         oldEvent.Location,
			NewValue:         newEvent.Location,
			Event:            *newEvent,
			DetectedAt:       time.Now(),
		}
		modifications = append(modifications, modification)
	}

	// Vérifier le changement d'horaire
	if !oldEvent.StartTime.Equal(newEvent.StartTime) || !oldEvent.EndTime.Equal(newEvent.EndTime) {
		oldTime := fmt.Sprintf("%s - %s", oldEvent.StartTime.Format("2006-01-02 15:04"), oldEvent.EndTime.Format("15:04"))
		newTime := fmt.Sprintf("%s - %s", newEvent.StartTime.Format("2006-01-02 15:04"), newEvent.EndTime.Format("15:04"))

		modification := models.EventModification{
			EventID:          newEvent.ID,
			AgendaID:         newEvent.AgendaID,
			ModificationType: "TIME_CHANGED",
			OldValue:         oldTime,
			NewValue:         newTime,
			Event:            *newEvent,
			DetectedAt:       time.Now(),
		}
		modifications = append(modifications, modification)
	}

	// Vérifier le changement de titre
	if oldEvent.Title != newEvent.Title {
		modification := models.EventModification{
			EventID:          newEvent.ID,
			AgendaID:         newEvent.AgendaID,
			ModificationType: "TITLE_CHANGED",
			OldValue:         oldEvent.Title,
			NewValue:         newEvent.Title,
			Event:            *newEvent,
			DetectedAt:       time.Now(),
		}
		modifications = append(modifications, modification)
	}

	return modifications
}

// publishModifications publie les modifications sur NATS
func publishModifications(modifications []models.EventModification) error {
	for _, mod := range modifications {
		data, err := json.Marshal(mod)
		if err != nil {
			return fmt.Errorf("erreur lors de la serialisation de la modification: %v", err)
		}

		if err := helpers.NatsConn.Publish(TopicModifications, data); err != nil {
			return fmt.Errorf("erreur lors de la publication de la modification: %v", err)
		}

		logrus.Infof("Modification publiee: %s pour l'evenement %s", mod.ModificationType, mod.Event.Title)
	}

	return nil
}
