package handler

import (
	"crm-obi/internal/model"
	"crm-obi/internal/service"
	"encoding/json"
	"net/http"
)

type DepartmentHandler struct {
	svc *service.DepartmentService
}

func NewDepartmentHandler(s *service.DepartmentService) *DepartmentHandler {
	return &DepartmentHandler{svc: s}
}

// GetDepartments godoc
// @Summary      Все отделы
// @Tags         departments
// @Security     BearerAuth
// @Success      200  {array}  model.Department
// @Failure 	 400  {object} model.ErrorResponse
// @Router       /api/departments [get]
func (h *DepartmentHandler) GetDepartments(w http.ResponseWriter, r *http.Request) {
	depts, err := h.svc.GetDepartments(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, depts)
}

// PostDepartment 	godoc
// @Summary      	Добавление отдела
// @Tags         	departments
// @Security     	BearerAuth
// @Param        	body  body      model.PostDepartmentRequest  true  "Название отдела"
// @Success      	201   {object}  model.PostDepartmentResponse
// @Failure      	400   {object}  model.ErrorResponse
// @Router       	/api/departments [post]
func (h *DepartmentHandler) PostDepartment(w http.ResponseWriter, r *http.Request) {
	var req model.PostDepartmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	resp, err := h.svc.PostDepartment(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, &resp)
}
