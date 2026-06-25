package taxpayerfilters

import "email-service-app/business/_cores/models"

type Output struct {
	Offices []models.TaxpayerOffice
	States  []models.TaxpayerState
}
