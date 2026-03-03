package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/rc-cristian/bia-consumption-service/internal/usecase"
)

type ConsumptionHandler struct {
	service *usecase.ConsumptionService
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(ErrorResponse{
		Error: message,
	})
}

func NewConsumptionHandler(service *usecase.ConsumptionService) *ConsumptionHandler {
	return &ConsumptionHandler{service: service}
}

func (h *ConsumptionHandler) GetConsumption(w http.ResponseWriter, r *http.Request) {

	query := r.URL.Query()

	meterIDsParam := query.Get("meters_ids")
	startDateParam := query.Get("start_date")
	endDateParam := query.Get("end_date")
	kindPeriod := query.Get("kind_period")

	
	if meterIDsParam == "" || startDateParam == "" || endDateParam == "" || kindPeriod == "" {
		writeJSONError(w, http.StatusBadRequest, "missing query params")
		return
	}

	meterIDStrings := strings.Split(meterIDsParam, ",")
	var meterIDs []int

	for _, idStr := range meterIDStrings {
		id, err := strconv.Atoi(strings.TrimSpace(idStr))
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid meter_id")
			return
		}
		meterIDs = append(meterIDs, id)
	}

	
	startDate, err := time.Parse("2006-01-02", startDateParam)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid start_date format (expected YYYY-MM-DD)")
		return
	}

	
	endDate, err := time.Parse("2006-01-02", endDateParam)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid end_date format (expected YYYY-MM-DD)")
		return
	}

	
	consumptions, err := h.service.GetConsumption(
		meterIDs,
		startDate,
		endDate,
		kindPeriod,
	)

	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(consumptions)
}