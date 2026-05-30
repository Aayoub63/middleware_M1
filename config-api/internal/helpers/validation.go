package helpers

import (
	"net/mail"
	"strings"

	"github.com/sirupsen/logrus"
)

// ValidateEmail valide le format d'une adresse email
func ValidateEmail(email string) bool {
	if email == "" {
		return false
	}
	_, err := mail.ParseAddress(email)
	return err == nil
}

// ValidateRequired vérifie qu'une chaîne n'est pas vide (après trim)
func ValidateRequired(value string) bool {
	return strings.TrimSpace(value) != ""
}

// ValidateEmailDomain vérifie que l'email appartient au domaine uca.fr
func ValidateEmailDomain(email string) bool {
	if !ValidateEmail(email) {
		return false
	}
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return false
	}
	return strings.HasSuffix(strings.ToLower(parts[1]), "uca.fr")
}

// LogValidationError log une erreur de validation
func LogValidationError(field string, value interface{}) {
	logrus.Warnf("Validation error: field '%s' with value '%v' is invalid", field, value)
}
