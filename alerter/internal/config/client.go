package config

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/sirupsen/logrus"

	"middleware/alerter/internal/models"
)

const ConfigAPIURL = "http://localhost:8082" // API Config (Agendas + Alertes) sur le port 8082
const maxRetries = 3
const retryDelay = 2 * time.Second

// httpClient avec timeout pour tous les appels HTTP
var httpClient = &http.Client{
	Timeout: 10 * time.Second,
}

// GetAlertsByAgendaId récupère les alertes pour un agenda avec retry
func GetAlertsByAgendaId(agendaID string) ([]models.Alert, error) {
	url := fmt.Sprintf("%s/alerts/agenda/%s", ConfigAPIURL, agendaID)

	var lastErr error
	for attempt := 1; attempt <= maxRetries; attempt++ {
		resp, err := httpClient.Get(url)
		if err != nil {
			lastErr = fmt.Errorf("erreur lors de la requete (tentative %d/%d): %v", attempt, maxRetries, err)
			if attempt < maxRetries {
				logrus.Warnf("%v, nouvelle tentative dans %v", lastErr, retryDelay)
				time.Sleep(retryDelay)
				continue
			}
			return nil, lastErr
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("erreur HTTP: %d", resp.StatusCode)
			if attempt < maxRetries && resp.StatusCode >= 500 {
				logrus.Warnf("%v, nouvelle tentative dans %v", lastErr, retryDelay)
				time.Sleep(retryDelay)
				continue
			}
			return nil, lastErr
		}

		var alerts []models.Alert
		if err := json.NewDecoder(resp.Body).Decode(&alerts); err != nil {
			return nil, fmt.Errorf("erreur lors du parsing: %v", err)
		}

		logrus.Infof("Recupere %d alerte(s) pour l'agenda %s", len(alerts), agendaID)
		return alerts, nil
	}

	return nil, lastErr
}
