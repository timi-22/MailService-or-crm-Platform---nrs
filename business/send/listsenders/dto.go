package listsenders

import "email-service-app/business/_cores/models"

type Input struct {
	UserID string
}

type Output struct {
	Senders []models.SmtpCredential
}
