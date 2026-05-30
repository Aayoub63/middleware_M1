package helpers

import (
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/sirupsen/logrus"
)

const NATSURL = "nats://127.0.0.1:4222"

var NatsConn *nats.Conn

// InitNATS initialise la connexion NATS
func InitNATS() error {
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
		return fmt.Errorf("erreur lors de la connexion a NATS: %v", err)
	}

	NatsConn = nc
	logrus.Info("Connecte a NATS avec succes")
	return nil
}

// CloseNATS ferme la connexion NATS
func CloseNATS() {
	if NatsConn != nil {
		NatsConn.Close()
		logrus.Info("Connexion NATS fermee")
	}
}


