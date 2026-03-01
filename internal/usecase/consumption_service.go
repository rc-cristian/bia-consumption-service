package usecase

import (
	"errors"
	"time"

	"github.com/rc-cristian/bia-consumption-service/internal/domain"
)

type ConsumptionService struct {
	repo domain.ConsumptionRepository
}

func NewConsumptionService(repo domain.ConsumptionRepository) *ConsumptionService {
	return &ConsumptionService{
		repo: repo,
	}
}

func (s *ConsumptionService) GetConsumption(
	meterIDs []int,
	startDate time.Time,
	endDate time.Time,
	kindPeriod string,
) ([]domain.Consumption, error) {


	if startDate.After(endDate) {
		return nil, errors.New("start_date cannot be after end_date")
	}


	if kindPeriod != "daily" && kindPeriod != "weekly" && kindPeriod != "monthly" {
		return nil, errors.New("invalid kind_period")
	}


	return s.repo.GetConsumptionByPeriod(
		meterIDs,
		startDate,
		endDate,
		kindPeriod,
	)
}