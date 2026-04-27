package handler

import (
	"crm-obi/internal/model"
	"crm-obi/internal/service"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type JournalHandler struct {
	svc *service.JournalService
}

func NewJournalHandler(s *service.JournalService) *JournalHandler {
	return &JournalHandler{svc: s}
}

// GetJournals 	godoc
// @Summary     Все журналы
// @Tags        journals
// @Security    BearerAuth
// @Success     200  {array}  model.Journal
// @Failure 	400  {object} model.ErrorResponse
// @Router      /api/journals [get]
func (h *JournalHandler) GetJournals(w http.ResponseWriter, r *http.Request) {
	journals, err := h.svc.GetJournals(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, journals)
}

// PostJournal 	 godoc
// @Summary      Добавление журнала
// @Tags         journals
// @Security     BearerAuth
// @Param        body  body      model.PostJournalRequest  true  "Данные о журнале"
// @Success      201   {object}  model.PostJournalResponse
// @Failure      400   {object}  model.ErrorResponse
// @Router       /api/journals [post]
func (h *JournalHandler) PostJournal(w http.ResponseWriter, r *http.Request) {
	var req model.PostJournalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	resp, err := h.svc.PostJournal(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, &resp)
}

// GetJournalEntries	godoc
// @Summary      		Записи конкретного журнала
// @Tags         		journals
// @Security     		BearerAuth
// @Param        		id   path  int  true  "ID журнала"
// @Success      		200  {array}   model.Device
// @Router       		/api/journals/{id}/entries [get]
func (h *JournalHandler) GetJournalEntries(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("id должен быть числом"))
		return
	}

	entries, err := h.svc.GetJournalEntries(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, entries)
}
