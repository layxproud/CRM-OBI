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

// GetDevices 	godoc
// @Summary 	Поиск устройств
// @Tags        devices
// @Param 		accounting_number 	query string false "Учетный номер"
// @Param 		last_name 			query string false "Фамилия"
// @Param 		department_id 		query string false "ID отдела"
// @Success 	200 {array} model.Device
// @Failure 	400 {object} model.ErrorResponse
// @Router 		/api/devices [get]
func (h *DeviceHandler) GetDevices(w http.ResponseWriter, r *http.Request) {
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
		devices, err := h.svc.GetByLastName(r.Context(), lastName)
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
		devices, err := h.svc.GetByDepartment(r.Context(), deptID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, devices)

	default:
		writeError(w, http.StatusBadRequest, fmt.Errorf("укажите accounting_number, last_name или department_id"))
	}
}

// PostDevice godoc
// @Summary 	Регистрация устройства
// @Tags        devices
// @Security    BearerAuth
// @Param 		body body 		model.PostDeviceRequest true "Данные об устройстве"
// @Success 	201 {object} 	model.RegisterResponse
// @Failure 	400 {object} 	model.ErrorResponse
// @Router 		/api/devices [post]
func (h *DeviceHandler) PostDevice(w http.ResponseWriter, r *http.Request) {
	var req model.PostDeviceRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	id, err := h.svc.PostDevice(r.Context(), &req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	resp := model.RegisterResponse{DeviceID: id}

	writeJSON(w, http.StatusCreated, resp)
}
