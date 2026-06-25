package resolvetaxpayers

import (
	"email-service-app/business/_cores/models"
	"email-service-app/business/send/_shared/contracts"
)

type Input struct {
	Filter contracts.TaxpayerQuery
}

type Output struct {
	Taxpayers []models.Taxpayer
	Total     int64
}
