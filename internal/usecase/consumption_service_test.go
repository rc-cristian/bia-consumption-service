package usecase

import (
	"reflect"
	"testing"
	"time"

	"github.com/rc-cristian/bia-consumption-service/internal/domain"
)


type mockConsumptionRepository struct {
	data []domain.Consumption
}

func (m *mockConsumptionRepository) GetConsumptionByPeriod(
	meterIDs []int,
	startDate time.Time,
	endDate time.Time,
	kindPeriod string,
) ([]domain.Consumption, error) {
	return m.data, nil
}

func TestGetConsumptionMonthly(t *testing.T) {

	mockData := []domain.Consumption{
		{
			MeterID:            1,
			ReadingDate:        time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			Active:             100,
			ReactiveInductive:  20,
			ReactiveCapacitive: 5,
			Exported:           2,
		},
	}

	mockRepo := &mockConsumptionRepository{
		data: mockData,
	}

	service := NewConsumptionService(mockRepo)

	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2025, 1, 31, 0, 0, 0, 0, time.UTC)

	result, err := service.GetConsumption(
		[]int{1},
		start,
		end,
		"monthly",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := &ConsumptionResponse{
		Period: []string{"JAN 2024"},
		DataGraph: []GraphResponse{
			{
				MeterID:            1,
				Address:            "Dirección mock",
				Active:             []float64{100},
				ReactiveInductive:  []float64{20},
				ReactiveCapacitive: []float64{5},
				Exported:           []float64{2},
			},
		},
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected %+v, got %+v", expected, result)
	}
}
func TestGetConsumptionInvalidPeriod(t *testing.T) {

	mockRepo := &mockConsumptionRepository{}
	service := NewConsumptionService(mockRepo)

	start := time.Now()
	end := time.Now()

	_, err := service.GetConsumption(
		[]int{1},
		start,
		end,
		"yearly",
	)

	if err == nil {
		t.Errorf("expected error for invalid kind_period")
	}
}

func TestGetConsumptionInvalidDateRange(t *testing.T) {

	mockRepo := &mockConsumptionRepository{}
	service := NewConsumptionService(mockRepo)

	start := time.Now()
	end := start.AddDate(0, 0, -1)

	_, err := service.GetConsumption(
		[]int{1},
		start,
		end,
		"monthly",
	)

	if err == nil {
		t.Errorf("expected error for invalid date range")
	}
}