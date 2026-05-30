package config

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/sirupsen/logrus"

	"middleware/scheduler/internal/models"
)

const ConfigAPIBaseURL = "http://localhost:8082" // Port 8082 pour éviter conflit avec Tomcat
const maxRetries = 3
const retryDelay = 2 * time.Second

// httpClient avec timeout pour tous les appels HTTP
var httpClient = &http.Client{
	Timeout: 10 * time.Second,
}

// GetAgendas récupère tous les agendas depuis l'API Config avec retry
func GetAgendas() ([]models.Agenda, error) {
	url := fmt.Sprintf("%s/agendas", ConfigAPIBaseURL)

	var lastErr error
	for attempt := 1; attempt <= maxRetries; attempt++ {
		resp, err := httpClient.Get(url)
		if err != nil {
			lastErr = fmt.Errorf("erreur lors de la récupération des agendas (tentative %d/%d): %v", attempt, maxRetries, err)
			if attempt < maxRetries {
				logrus.Warnf("%v, nouvelle tentative dans %v", lastErr, retryDelay)
				time.Sleep(retryDelay)
				continue
			}
			logrus.Errorf("Erreur lors de la récupération des agendas après %d tentatives: %v", maxRetries, err)
			return nil, lastErr
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("API Config a retourné le statut %d", resp.StatusCode)
			if attempt < maxRetries && resp.StatusCode >= 500 {
				logrus.Warnf("%v, nouvelle tentative dans %v", lastErr, retryDelay)
				time.Sleep(retryDelay)
				continue
			}
			return nil, lastErr
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("erreur lors de la lecture de la réponse: %v", err)
		}

		var agendas []models.Agenda
		if err := json.Unmarshal(body, &agendas); err != nil {
			return nil, fmt.Errorf("erreur lors du parsing JSON: %v", err)
		}

		return agendas, nil
	}

	return nil, lastErr
}

// GetEnabledAgendas récupère uniquement les agendas activés
func GetEnabledAgendas() ([]models.Agenda, error) {
	agendas, err := GetAgendas()
	if err != nil {
		return nil, err
	}

	var enabledAgendas []models.Agenda
	for _, agenda := range agendas {
		if agenda.Enabled {
			enabledAgendas = append(enabledAgendas, agenda)
		}
	}

	return enabledAgendas, nil
}
