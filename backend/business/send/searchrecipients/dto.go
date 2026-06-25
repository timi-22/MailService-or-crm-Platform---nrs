package searchrecipients

import "email-service-app/business/_cores/models"

type Input struct {
	Query string
	Limit int
}

type Output struct {
	Recipients []models.Recipient
}
