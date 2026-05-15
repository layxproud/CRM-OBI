package handler

import (
	"crm-obi/internal/service"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type AuditHandler struct {
	svc *service.AuditService
}

func NewAuditHandler(svc *service.AuditService) *AuditHandler {
	return &AuditHandler{svc: svc}
}

// GetByDevice godoc
// @Summary      История изменений устройства
// @Tags         audit
// @Security     BearerAuth
// @Param        id   path  int  true  "ID устройства"
// @Success      200  {array}   model.AuditEntry
// @Failure      400  {object}  model.ErrorResponse
// @Failure      500  {object}  model.ErrorResponse
// @Router       /api/devices/{id}/history [get]
func (h *AuditHandler) GetByDevice(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("id должен быть числом"))
		return
	}

	entries, err := h.svc.GetByDevice(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, entries)
}
