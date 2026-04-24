package handler

import (
	"crm-obi/internal/service"
	"encoding/json"
	"errors"
	"net/http"
)

type DeviceHandler struct {
	service *service.DeviceService
}

func NewDeviceHandler(s *service.DeviceService) *DeviceHandler {
	return &DeviceHandler{service: s}
}

// GetDevice godoc
// @Summary Получить устройство по учетному номеру
// @Param accounting_number query string true "Accounting Number"
// @Success 200 {object} model.Device
// @Failure 404
// @Router /api/devices [get]
func (h *DeviceHandler) GetDevice(w http.ResponseWriter, r *http.Request) {
	number := r.URL.Query().Get("accounting_number")
	if number == "" {
		http.Error(w, "missing accounting_number", http.StatusBadRequest)
		return
	}

	device, err := h.service.GetByAccountingNumber(r.Context(), number)
	if err != nil {
		if errors.Is(err, service.ErrDeviceNotFound) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}

		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(device)
}
