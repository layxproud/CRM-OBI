package handler

import (
	"crm-obi/internal/service"
	"net/http"
)

type DictionaryHandler struct {
	svc *service.DictionaryService
}

func NewDictionaryHandler(svc *service.DictionaryService) *DictionaryHandler {
	return &DictionaryHandler{svc: svc}
}

// GetDictionaries godoc
// @Summary      Все справочники
// @Tags         dictionaries
// @Security     BearerAuth
// @Success      200  {object}  model.Dictionaries
// @Failure 	 400  {object} 	model.ErrorResponse
// @Router       /api/dictionaries [get]
func (h *DictionaryHandler) GetDictionaries(w http.ResponseWriter, r *http.Request) {
	dicts, err := h.svc.GetDictionaries(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, dicts)
}
