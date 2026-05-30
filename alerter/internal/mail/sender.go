package mail

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/adrg/frontmatter"
	"github.com/sirupsen/logrus"

	"middleware/alerter/internal/models"
)

const MailAPIURL = "https://mail-api.edu.forestier.re/mail"

// getMailToken récupère le token depuis la variable d'environnement ou retourne une valeur par défaut
func getMailToken() string {
	token := os.Getenv("MAIL_API_TOKEN")
	if token == "" {
		logrus.Warn("MAIL_API_TOKEN non défini, utilisation d'une valeur par défaut (peut échouer)")
		// Valeur par défaut pour compatibilité, mais devrait être configurée
		return "sBWrBnhwNRYsZsKGApRNreHaYMjCCnIqFchwAwbh"
	}
	return token
}

//go:embed templates
var embeddedTemplates embed.FS

type Matter struct {
	Subject string `yaml:"subject"`
}

// GetStringFromEmbeddedTemplate parse un template et retourne le contenu + frontmatter
func GetStringFromEmbeddedTemplate(templatePath string, data interface{}) (content string, matter Matter, err error) {
	var temp *template.Template

	temp, err = template.ParseFS(embeddedTemplates, templatePath)
	if err != nil {
		return
	}

	var tpl bytes.Buffer
	if err = temp.Execute(&tpl, data); err != nil {
		return
	}

	var mailContent []byte
	mailContent, err = frontmatter.Parse(strings.NewReader(tpl.String()), &matter)
	if err == nil {
		content = string(mailContent)
	}

	return
}

// SendMail envoie un email via l'API mail.edu.forestier.re
func SendMail(to string, modification models.EventModification) error {
	// Préparer les données du template
	templateData := models.MailTemplateData{
		EventName:        modification.Event.Title,
		ModificationType: modification.ModificationType,
		OldValue:         modification.OldValue,
		NewValue:         modification.NewValue,
		Location:         modification.Event.Location,
		StartTime:        modification.Event.StartTime.Format("02/01/2006 15:04"),
		EndTime:          modification.Event.EndTime.Format("02/01/2006 15:04"),
	}

	// Parser le template HTML
	htmlContent, matter, err := GetStringFromEmbeddedTemplate("templates/alert.html", templateData)
	if err != nil {
		return fmt.Errorf("erreur lors du parsing HTML: %v", err)
	}

	// Utiliser le HTML comme contenu (l'API n'accepte qu'un seul champ content)
	// Les clients email modernes gèrent bien le HTML
	content := htmlContent

	// Préparer la requête selon le Swagger de l'API mail
	payload := map[string]interface{}{
		"recipient": to,
		"subject":   matter.Subject,
		"content":   content,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("erreur lors de la serialisation: %v", err)
	}

	req, err := http.NewRequest("POST", MailAPIURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("erreur lors de la creation de la requete: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	// Selon le Swagger: apiKey in header avec le nom "Authorization"
	// Le format semble être juste le token, pas "Bearer " + token
	req.Header.Set("Authorization", getMailToken())

	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("erreur lors de l'envoi: %v", err)
	}
	defer resp.Body.Close()

	// L'API retourne 204 (No Content) selon le Swagger
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		// Lire le body pour voir l'erreur exacte
		bodyBytes := make([]byte, 1024)
		n, _ := resp.Body.Read(bodyBytes)
		errorBody := string(bodyBytes[:n])
		logrus.Errorf("Erreur HTTP %d - Body: %s - Payload: %s", resp.StatusCode, errorBody, string(jsonData))
		return fmt.Errorf("erreur HTTP: %d - %s", resp.StatusCode, errorBody)
	}

	logrus.Infof("Email envoye avec succes a %s pour l'evenement %s", to, modification.Event.Title)
	return nil
}
