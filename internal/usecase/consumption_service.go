package usecase

import (
	"errors"
	"strings"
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

type ConsumptionResponse struct {
	Period    []string        `json:"period"`
	DataGraph []GraphResponse `json:"data_graph"`
}

type GraphResponse struct {
	MeterID            int       `json:"meter_id"`
	Address            string    `json:"address"`
	Active             []float64 `json:"active"`
	ReactiveInductive  []float64 `json:"reactive_inductive"`
	ReactiveCapacitive []float64 `json:"reactive_capacitive"`
	Exported           []float64 `json:"exported"`
}

func (s *ConsumptionService) GetConsumption(
	meterIDs []int,
	startDate time.Time,
	endDate time.Time,
	kindPeriod string,
) (*ConsumptionResponse, error) {

	if startDate.After(endDate) {
		return nil, errors.New("start_date cannot be after end_date")
	}

	if kindPeriod != "daily" && kindPeriod != "weekly" && kindPeriod != "monthly" {
		return nil, errors.New("invalid kind_period")
	}

	records, err := s.repo.GetConsumptionByPeriod(
		meterIDs,
		startDate,
		endDate,
		kindPeriod,
	)
	if err != nil {
		return nil, err
	}

	periods := []string{}
	dataMap := make(map[int]*GraphResponse)

	for _, record := range records {

		
		label := formatPeriod(record.ReadingDate, kindPeriod)
		periods = append(periods, label)

		
		if _, exists := dataMap[record.MeterID]; !exists {
			dataMap[record.MeterID] = &GraphResponse{
				MeterID: record.MeterID,
				Address: "Dirección mock", 
			}
		}

		dataMap[record.MeterID].Active = append(dataMap[record.MeterID].Active, record.Active)
		dataMap[record.MeterID].ReactiveInductive = append(dataMap[record.MeterID].ReactiveInductive, record.ReactiveInductive)
		dataMap[record.MeterID].ReactiveCapacitive = append(dataMap[record.MeterID].ReactiveCapacitive, record.ReactiveCapacitive)
		dataMap[record.MeterID].Exported = append(dataMap[record.MeterID].Exported, record.Exported)
	}


	var dataGraph []GraphResponse
	for _, v := range dataMap {
		dataGraph = append(dataGraph, *v)
	}

	return &ConsumptionResponse{
		Period:    periods,
		DataGraph: dataGraph,
	}, nil
}

func formatPeriod(date time.Time, kind string) string {

	switch kind {

	case "daily":
		return strings.ToUpper(date.Format("Jan 2"))

	case "weekly":
		start := date
		end := date.AddDate(0, 0, 6)
		return strings.ToUpper(start.Format("Jan 2")) + " - " + strings.ToUpper(end.Format("Jan 2"))

	case "monthly":
		return strings.ToUpper(date.Format("Jan 2006"))

	default:
		return ""
	}
}
