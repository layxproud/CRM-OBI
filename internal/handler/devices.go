package handler

import (
	"crm-obi/internal/model"
	"crm-obi/internal/service"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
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

// Sign godoc
// @Summary      Выдать устройство (подпись + статус ACTIVE)
// @Tags         devices
// @Security     BearerAuth
// @Param        id   path  int  true  "ID устройства"
// @Success      204
// @Failure      400  {object}  model.ErrorResponse
// @Router       /api/devices/{id}/sign [patch]
func (h *DeviceHandler) Sign(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("id должен быть числом"))
		return
	}

	if err := h.svc.Sign(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// UpdateStatus godoc
// @Summary      Изменить статус устройства
// @Tags         devices
// @Security     BearerAuth
// @Param        id   path  int  true  "ID устройства"
// @Param 		 body body 	model.UpdateStatusRequest true "Новый статус устройства"
// @Success      204
// @Failure      400  {object}  model.ErrorResponse
// @Router       /api/devices/{id}/status [patch]
func (h *DeviceHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("id должен быть числом"))
		return
	}

	var req model.UpdateStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid request body"))
		return
	}

	if err := h.svc.UpdateStatus(r.Context(), id, &req); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// UpdateEmployee godoc
// @Summary      Переписать устройство на другого сотрудника
// @Tags         devices
// @Security     BearerAuth
// @Param        id   path  int  true  "ID устройства"
// @Param 		 body body 	model.UpdateEmployeeRequest true "Новый владелец устройства"
// @Success      204
// @Failure      400  {object}  model.ErrorResponse
// @Router       /api/devices/{id}/employee [patch]
func (h *DeviceHandler) UpdateEmployee(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("id должен быть числом"))
		return
	}

	var req model.UpdateEmployeeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid request body"))
		return
	}

	if err := h.svc.UpdateEmployee(r.Context(), id, &req); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
