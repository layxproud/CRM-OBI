package handler

import (
	"crm-obi/internal/service"
	"errors"
	"fmt"
	"net/http"
	"strconv"
)

type DeviceHandler struct {
	svc *service.DeviceService
}

func NewDeviceHandler(s *service.DeviceService) *DeviceHandler {
	return &DeviceHandler{svc: s}
}

// GetDevice godoc
// @Summary 	Поиск устройств
// @Param 		accounting_number 	query string false "Учетный номер"
// @Param 		last_name 			query string false "Фамилия"
// @Param 		department_id 		query string false "ID отдела"
// @Success 	200 {array} model.Device
// @Failure 	400 {object} model.ErrorResponse
// @Router 		/api/devices [get]
func (h *DeviceHandler) GetDevice(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	number := q.Get("accounting_number")
	lastName := q.Get("last_name")
	deptIdStr := q.Get("department_id")

	switch {
	case number != "":
		device, err := h.svc.GetByAccountingNumber(r.Context(), number)
		if err != nil {
			if errors.Is(err, service.ErrNotFound) {
				writeError(w, http.StatusNotFound, err)
				return
			}
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, device)

	case lastName != "":
		devices, err := h.svc.SearchByLastName(r.Context(), lastName)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, devices)

	case deptIdStr != "":
		deptID, err := strconv.Atoi(deptIdStr)
		if err != nil {
			writeError(w, http.StatusBadRequest, fmt.Errorf("department_id должен быть числом"))
			return
		}
		devices, err := h.svc.SearchByDepartment(r.Context(), deptID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, devices)

	default:
		writeError(w, http.StatusBadRequest, fmt.Errorf("укажите accounting_number, last_name или department_id"))
	}
}
