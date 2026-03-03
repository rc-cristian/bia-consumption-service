package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rc-cristian/bia-consumption-service/internal/usecase"
)

func TestGetConsumption_MissingParams(t *testing.T) {

	service := &usecase.ConsumptionService{}
	handler := NewConsumptionHandler(service)

	req := httptest.NewRequest(http.MethodGet, "/consumption", nil)
	rec := httptest.NewRecorder()

	handler.GetConsumption(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}
