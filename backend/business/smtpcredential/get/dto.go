package get

import "email-service-app/business/_cores/models"

type Input struct {
	ID     string
	UserID string
}

type Output struct {
	Credential models.SmtpCredential
}
