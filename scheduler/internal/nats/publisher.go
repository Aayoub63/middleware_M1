package nats

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/sirupsen/logrus"

	"middleware/scheduler/internal/models"
)

const NATSURL = "nats://127.0.0.1:4222"
const TopicEvents = "timetable.events"

// Publisher gère la connexion et la publication sur NATS
type Publisher struct {
	conn *nats.Conn
}

// NewPublisher crée un nouveau publisher et se connecte à NATS
func NewPublisher() (*Publisher, error) {
	// Options de connexion simplifiées
	opts := []nats.Option{
		nats.Timeout(20 * time.Second),
		nats.RetryOnFailedConnect(true),
		nats.MaxReconnects(3),
		nats.ReconnectWait(2 * time.Second),
		nats.DisconnectErrHandler(func(nc *nats.Conn, err error) {
			if err != nil {
				logrus.Warnf("Deconnexion NATS: %v", err)
			}
		}),
		nats.ReconnectHandler(func(nc *nats.Conn) {
			logrus.Info("Reconnexion a NATS reussie")
		}),
	}
	
	logrus.Infof("Tentative de connexion a NATS: %s", NATSURL)
	nc, err := nats.Connect(NATSURL, opts...)
	if err != nil {
		return nil, fmt.Errorf("erreur lors de la connexion a NATS: %v", err)
	}

	logrus.Info("Connecte a NATS avec succes")
	return &Publisher{conn: nc}, nil
}

// PublishEvent publie un événement sur le topic timetable.events
func (p *Publisher) PublishEvent(event models.Event) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("erreur lors de la sérialisation de l'événement: %v", err)
	}

	if err := p.conn.Publish(TopicEvents, data); err != nil {
		return fmt.Errorf("erreur lors de la publication sur NATS: %v", err)
	}

	logrus.Debugf("Événement publié sur %s: %s", TopicEvents, event.Title)
	return nil
}

// Close ferme la connexion NATS
func (p *Publisher) Close() {
	if p.conn != nil {
		p.conn.Close()
		logrus.Info("Connexion NATS fermée")
	}
}


