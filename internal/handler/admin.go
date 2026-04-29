package handler

import (
	"crm-obi/internal/service"
	"net/http"
)

type AdminHandler struct {
	svc *service.AdminService
}

func NewAdminHandler(s *service.AdminService) *AdminHandler {
	return &AdminHandler{svc: s}
}

// GetOrphans 	godoc
// @Summary     Получить устройства без владельца
// @Tags        admin
// @Security    BearerAuth
// @Success     200  {array}  model.OrphanDevice
// @Failure 	400  {object} model.ErrorResponse
// @Router      /api/admin/orphans [get]
func (h *AdminHandler) GetOrphans(w http.ResponseWriter, r *http.Request) {
	orphans, err := h.svc.GetOrphans(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, orphans)
}

// GetUnsigned 	godoc
// @Summary     Получить неподписанные устройства
// @Tags        admin
// @Security    BearerAuth
// @Success     200  {array}  model.Device
// @Failure 	400  {object} model.ErrorResponse
// @Router      /api/admin/unsigned [get]
func (h *AdminHandler) GetUnsigned(w http.ResponseWriter, r *http.Request) {
	orphans, err := h.svc.GetUnsigned(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, orphans)
}

// GetReady 	godoc
// @Summary     Получить готовые к выдаче устройства
// @Tags        admin
// @Security    BearerAuth
// @Success     200  {array}  model.Device
// @Failure 	400  {object} model.ErrorResponse
// @Router      /api/admin/ready [get]
func (h *AdminHandler) GetReady(w http.ResponseWriter, r *http.Request) {
	orphans, err := h.svc.GetReady(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, orphans)
}
