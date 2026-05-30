package ical

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gofrs/uuid"
	"github.com/sirupsen/logrus"

	"middleware/scheduler/internal/models"
)

// FetchCalendar récupère le contenu iCal depuis une URL
func FetchCalendar(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("erreur lors de la récupération du calendrier: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("le serveur a retourné le statut %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

// ParseCalendar parse le contenu iCal et retourne une liste d'événements
func ParseCalendar(icalContent string, agendaID string) ([]models.Event, error) {
	lines := strings.Split(icalContent, "\n")
	var events []models.Event
	currentlyParsing := false
	tmpEvent := models.Event{
		AgendaID: agendaID,
	}
	var currentField string

	for _, line := range lines {
		// Supprimer les retours chariot mais garder les espaces pour les lignes multiples
		line = strings.Replace(line, "\r", "", -1)

		// Ne pas trim si la ligne commence par un espace (ligne de continuation)
		isContinuation := strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")
		trimmedLine := strings.TrimSpace(line)

		if strings.HasPrefix(trimmedLine, "BEGIN:VEVENT") {
			currentlyParsing = true
			tmpEvent = models.Event{
				AgendaID: agendaID,
			}
			currentField = ""
		} else if strings.HasPrefix(trimmedLine, "END:VEVENT") {
			if currentlyParsing {
				// Générer un ID si UID n'est pas présent
				if tmpEvent.UID == "" {
					newUUID, err := uuid.NewV4()
					if err != nil {
						logrus.Warnf("Erreur lors de la generation de l'UUID: %v", err)
						tmpEvent.ID = fmt.Sprintf("event-%d", time.Now().UnixNano())
					} else {
						tmpEvent.ID = newUUID.String()
					}
				} else {
					tmpEvent.ID = tmpEvent.UID
				}

				// S'assurer que LastUpdated est défini
				if tmpEvent.LastUpdated.IsZero() {
					tmpEvent.LastUpdated = time.Now()
				}

				events = append(events, tmpEvent)
				currentlyParsing = false
				currentField = ""
			}
		} else if currentlyParsing {
			if isContinuation && currentField != "" {
				// Ligne de continuation - ajouter à la description
				if currentField == "DESCRIPTION" {
					tmpEvent.Description += "\n" + strings.TrimSpace(line)
				}
			} else {
				// Nouvelle ligne de champ
				parseICalLine(trimmedLine, &tmpEvent, &currentField)
			}
		}
	}

	return events, nil
}

// parseICalLine parse une ligne iCal et met à jour l'événement
func parseICalLine(line string, event *models.Event, currentField *string) {
	if strings.HasPrefix(line, "UID:") {
		event.UID = strings.TrimPrefix(line, "UID:")
		*currentField = "UID"
	} else if strings.HasPrefix(line, "SUMMARY:") {
		event.Title = strings.TrimPrefix(line, "SUMMARY:")
		*currentField = "SUMMARY"
	} else if strings.HasPrefix(line, "DESCRIPTION:") {
		event.Description = strings.TrimPrefix(line, "DESCRIPTION:")
		*currentField = "DESCRIPTION"
	} else if strings.HasPrefix(line, "LOCATION:") {
		event.Location = strings.TrimPrefix(line, "LOCATION:")
		*currentField = "LOCATION"
	} else if strings.HasPrefix(line, "DTSTART") {
		// Gérer DTSTART avec ou sans paramètres (ex: DTSTART;TZID=Europe/Paris:20251228T152000)
		parts := strings.Split(line, ":")
		if len(parts) >= 2 {
			dateStr := parts[len(parts)-1]
			if t, err := time.Parse("20060102T150405Z", dateStr); err == nil {
				event.StartTime = t
			} else if t, err := time.Parse("20060102T150405", dateStr); err == nil {
				event.StartTime = t
			} else {
				logrus.Warnf("Impossible de parser DTSTART: %s", dateStr)
			}
		}
		*currentField = "DTSTART"
	} else if strings.HasPrefix(line, "DTEND") {
		parts := strings.Split(line, ":")
		if len(parts) >= 2 {
			dateStr := parts[len(parts)-1]
			if t, err := time.Parse("20060102T150405Z", dateStr); err == nil {
				event.EndTime = t
			} else if t, err := time.Parse("20060102T150405", dateStr); err == nil {
				event.EndTime = t
			} else {
				logrus.Warnf("Impossible de parser DTEND: %s", dateStr)
			}
		}
		*currentField = "DTEND"
	} else if strings.HasPrefix(line, "LAST-MODIFIED:") {
		dateStr := strings.TrimPrefix(line, "LAST-MODIFIED:")
		if t, err := time.Parse("20060102T150405Z", dateStr); err == nil {
			event.LastUpdated = t
		} else {
			logrus.Warnf("Impossible de parser LAST-MODIFIED: %s", dateStr)
		}
		*currentField = "LAST-MODIFIED"
	} else {
		*currentField = ""
	}
}

// getNbWeeks récupère le nombre de semaines depuis la variable d'environnement ou retourne la valeur par défaut
func getNbWeeks() int {
	nbWeeksStr := os.Getenv("NB_WEEKS")
	if nbWeeksStr == "" {
		return 8 // Valeur par défaut
	}

	nbWeeks, err := strconv.Atoi(nbWeeksStr)
	if err != nil {
		logrus.Warnf("Impossible de parser NB_WEEKS (%s), utilisation de la valeur par défaut (8)", nbWeeksStr)
		return 8
	}

	if nbWeeks <= 0 {
		logrus.Warnf("NB_WEEKS doit être positif (%d), utilisation de la valeur par défaut (8)", nbWeeks)
		return 8
	}

	return nbWeeks
}

// BuildCalendarURL construit l'URL iCal pour un UCA ID
func BuildCalendarURL(ucaID string) string {
	// Format de l'URL selon les spécifications du TP
	// Supporte plusieurs UCA IDs séparés par des virgules
	// nbWeeks est configurable via la variable d'environnement NB_WEEKS (défaut: 8)
	nbWeeks := getNbWeeks()
	return fmt.Sprintf("https://edt.uca.fr/jsp/custom/modules/plannings/anonymous_cal.jsp?resources=%s&projectId=3&calType=ical&nbWeeks=%d&displayConfigId=128", ucaID, nbWeeks)
}
