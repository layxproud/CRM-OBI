package handler

import (
	"crm-obi/internal/model"
	"crm-obi/internal/service"
	"encoding/json"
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

// SearchDevices godoc
// @Summary 	Поиск устройств
// @Tags        devices
// @Param 		accounting_number 	query string false "Учетный номер"
// @Param 		last_name 			query string false "Фамилия"
// @Param 		department_id 		query string false "ID отдела"
// @Success 	200 {array} model.Device
// @Failure 	400 {object} model.ErrorResponse
// @Router 		/api/devices [get]
func (h *DeviceHandler) SearchDevices(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	number := q.Get("accounting_number")
	lastName := q.Get("last_name")
	deptIdStr := q.Get("department_id")

	switch {
	case number != "":
		device, err := h.svc.SearchByAccountingNumber(r.Context(), number)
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

// RegisterDevice godoc
// @Summary 	Регистрация устройств
// @Tags        devices
// @Security    BearerAuth
// @Param 		body body 		model.RegisterDeviceRequest true "Данные об устройстве"
// @Success 	201 {object} 	model.RegisterResponse
// @Failure 	400 {object} 	model.ErrorResponse
// @Router 		/api/devices [post]
func (h *DeviceHandler) RegisterDevice(w http.ResponseWriter, r *http.Request) {
	var req model.RegisterDeviceRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	id, err := h.svc.RegisterDevice(r.Context(), &req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	resp := model.RegisterResponse{DeviceID: id}

	writeJSON(w, http.StatusCreated, resp)
}
