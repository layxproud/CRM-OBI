package handler

import (
	"crm-obi/internal/model"
	"crm-obi/internal/service"
	"encoding/json"
	"net/http"
)

type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(s *service.UserService) *UserHandler {
	return &UserHandler{svc: s}
}

// PostUser 	 godoc
// @Summary      Добавление пользователя
// @Tags         users
// @Security     BearerAuth
// @Param        body  body      model.PostUserRequest  true  "Данные пользователя"
// @Success      201   {object}  model.PostUserResponse
// @Failure      400   {object}  model.ErrorResponse
// @Router       /api/users [post]
func (h *UserHandler) PostUser(w http.ResponseWriter, r *http.Request) {
	var req model.PostUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	resp, err := h.svc.PostUser(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, &resp)
}
