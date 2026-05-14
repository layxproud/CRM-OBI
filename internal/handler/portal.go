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

type PortalHandler struct {
	svc *service.PortalService
}

func NewPortalHandler(s *service.PortalService) *PortalHandler {
	return &PortalHandler{svc: s}
}

// GetNews 		godoc
// @Summary     Все новости
// @Tags        portal
// @Security    BearerAuth
// @Success     200  {array}  model.News
// @Failure 	400  {object} model.ErrorResponse
// @Router      /api/portal/news [get]
func (h *PortalHandler) GetNews(w http.ResponseWriter, r *http.Request) {
	news, err := h.svc.GetNews(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, news)
}

// PostNews 	 godoc
// @Summary      Добавление новости
// @Tags         portal
// @Security     BearerAuth
// @Param        body  body      model.PostNewsRequest  true  "Новая новость"
// @Success      201   {object}  model.PostNewsResponse
// @Failure      400   {object}  model.ErrorResponse
// @Router       /api/portal/news [post]
func (h *PortalHandler) PostNews(w http.ResponseWriter, r *http.Request) {
	var req model.PostNewsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	id, err := h.svc.PostNews(r.Context(), &req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusCreated, &model.PostNewsResponse{ID: id})
}

// UpdateNews 	 godoc
// @Summary      Отредактировать новость
// @Tags         portal
// @Security     BearerAuth
// @Param        id   path  int  true  "ID новости"
// @Param 		 body body 	model.UpdateNewsRequest true "Новые данные"
// @Success      204
// @Failure      400  {object}  model.ErrorResponse
// @Router       /api/portal/news/{id} [patch]
func (h *PortalHandler) UpdateNews(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("id должен быть числом"))
		return
	}

	var req model.UpdateNewsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid request body"))
		return
	}

	if err := h.svc.UpdateNews(r.Context(), id, &req); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DeleteNews 	 godoc
// @Summary      Удаление новости
// @Tags         portal
// @Security     BearerAuth
// @Param        id   path  int  true  "ID новости"
// @Success      204
// @Failure      400   {object}  model.ErrorResponse
// @Router       /api/portal/news/{id} [delete]
func (h *PortalHandler) DeleteNews(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("id должен быть числом"))
		return
	}

	if err := h.svc.DeleteNews(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GetDocuments 	godoc
// @Summary     	Регламенты и НПА
// @Tags        	portal
// @Security    	BearerAuth
// @Success     	200  {array}  model.Document
// @Failure 		400  {object} model.ErrorResponse
// @Router      	/api/portal/documents [get]
func (h *PortalHandler) GetDocuments(w http.ResponseWriter, r *http.Request) {
	docs, err := h.svc.GetDocuments(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, docs)
}

// PostDocument	 godoc
// @Summary      Добавление документа
// @Tags         portal
// @Security     BearerAuth
// @Param        body  body      model.PostDocumentRequest  true  "Новый документ"
// @Success      201   {object}  model.PostDocumentResponse
// @Failure      400   {object}  model.ErrorResponse
// @Router       /api/portal/documents [post]
func (h *PortalHandler) PostDocument(w http.ResponseWriter, r *http.Request) {
	var req model.PostDocumentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	id, err := h.svc.PostDocument(r.Context(), &req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusCreated, &model.PostDocumentResponse{ID: id})
}

// UpdateDocument	godoc
// @Summary      	Отредактировать документ
// @Tags         	portal
// @Security     	BearerAuth
// @Param        	id   path  int  true  "ID документа"
// @Param 		 	body body 	model.PostDocumentRequest true "Новые данные"
// @Success      	204
// @Failure      	400  {object}  model.ErrorResponse
// @Router       	/api/portal/documents/{id} [patch]
func (h *PortalHandler) UpdateDocument(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("id должен быть числом"))
		return
	}

	var req model.PostDocumentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid request body"))
		return
	}

	if err := h.svc.UpdateDocument(r.Context(), id, &req); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DeleteDocument	godoc
// @Summary      	Удаление документа
// @Tags         	portal
// @Security     	BearerAuth
// @Param        	id   path  int  true  "ID документа"
// @Success      	204
// @Failure      	400   {object}  model.ErrorResponse
// @Router       	/api/portal/documents/{id} [delete]
func (h *PortalHandler) DeleteDocument(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("id должен быть числом"))
		return
	}

	if err := h.svc.DeleteDocument(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *PortalHandler) ServeDocument(w http.ResponseWriter, r *http.Request) {
	file := chi.URLParam(r, "file")

	http.ServeFile(w, r, "./storage/documents/"+file)
}

func (h *PortalHandler) DownloadDocument(w http.ResponseWriter, r *http.Request) {
	file := chi.URLParam(r, "file")

	w.Header().Set("Content-Disposition", "attachment; filename="+file)
	http.ServeFile(w, r, "./storage/documents/"+file)
}
