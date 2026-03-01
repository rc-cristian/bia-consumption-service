package domain

import "time"

type ConsumptionRepository interface {
	GetConsumptionByPeriod(
		meterIDs []int,
		startDate time.Time,
		endDate time.Time,
		kindPeriod string,
	) ([]Consumption, error)
}