package handler

import (
	"crm-obi/internal/model"
	"crm-obi/internal/service"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type EmployeeHandler struct {
	svc *service.EmployeeService
}

func NewEmployeeHandler(s *service.EmployeeService) *EmployeeHandler {
	return &EmployeeHandler{svc: s}
}

// GetEmployees 	godoc
// @Summary      	Поиск сотрудников
// @Tags         	employees
// @Security     	BearerAuth
// @Param 		 	department_id 	query string false "ID отдела"
// @Success      	200  {array}  	model.Employee
// @Failure 	 	400  {object} 	model.ErrorResponse
// @Router       	/api/employees [get]
func (h *EmployeeHandler) GetEmployees(w http.ResponseWriter, r *http.Request) {
	deptIdStr := r.URL.Query().Get("department_id")
	switch {
	case deptIdStr != "":
		deptID, err := strconv.Atoi(deptIdStr)
		if err != nil {
			writeError(w, http.StatusBadRequest, fmt.Errorf("department_id должен быть числом"))
			return
		}
		employees, err := h.svc.GetByDepartment(r.Context(), deptID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, employees)

	default:
		employees, err := h.svc.GetAll(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, employees)
	}

}

// PostEmployee 	godoc
// @Summary      	Добавление сотрудника
// @Tags         	employees
// @Security     	BearerAuth
// @Param        	body  body      model.PostEmployeeRequest  true  "Данные о сотруднике"
// @Success      	201   {object}  model.PostEmployeeResponse
// @Failure      	400   {object}  model.ErrorResponse
// @Router       	/api/employees [post]
func (h *EmployeeHandler) PostEmployee(w http.ResponseWriter, r *http.Request) {
	var req model.PostEmployeeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	resp, err := h.svc.PostEmployee(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, &resp)
}
