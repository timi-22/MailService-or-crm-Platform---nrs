package get

import "email-service-app/business/_cores/models"

type Input struct {
	ID string
}

type Output struct {
	Template models.EmailTemplate
}
