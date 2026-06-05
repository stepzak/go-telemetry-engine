package http_adapter

import (
	"encoding/json"
	"net/http"
	"telemetry-engine/internal/domain"
	"telemetry-engine/internal/usecase/createtelemetry"
)

type TelemetryHandler struct {
	usecase *createtelemetry.UseCase
}

func NewTelemetryHandler(uc *createtelemetry.UseCase) * TelemetryHandler{
	return &TelemetryHandler{usecase: uc}
}

func (h *TelemetryHandler) CreateTelemetryHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var sd domain.SensorData
	err := json.NewDecoder(r.Body).Decode(&sd)
	if err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	req := createtelemetry.Request{
		DeviceId: sd.DeviceID,
		Temperature: sd.Temperature,
		Humidity: sd.Humidity,
		Timestamp: sd.Timestamp,
	}
	tel, err := h.usecase.Handle(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tel)
}