package handler

import (
	"net/http"
	"time"

	"github.com/vanchaooo/go-marketplace/internal/model"
	"github.com/vanchaooo/go-marketplace/internal/service"
)

type UserHandler struct {
	users *service.UserService
}

func NewUserHandler(users *service.UserService) *UserHandler {
	return &UserHandler{users: users}
}

type createUserRequest struct {
	Name string `json:"name"`
}

type renameUserRequest struct {
	Name string `json:"name"`
}

type userResponse struct {
	ID int64 `json:"id"`
	Name string `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

func userToResponse(user model.User) userResponse {
	return userResponse{
		ID: user.ID,
		Name: user.Name,
		CreatedAt: user.CreatedAt,
	}
}

func (h *UserHandler) RenameUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseInt64(r, "user_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный ID")
		return
	}

	var request renameUserRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON")
		return
	}

	user, err := h.users.RenameUser(r.Context(), id, request.Name)
	if err != nil {
		handleServiceErrors(w, err)
		return
	}

	_ = writeJSON(w, http.StatusOK, userToResponse(user))
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseInt64(r, "user_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный ID")
		return
	}

	if err := h.users.DeleteUser(r.Context(), id); err != nil {
		handleServiceErrors(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseInt64(r, "user_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный ID")
		return
	}

	user, err := h.users.GetUser(r.Context(), id)
	if err != nil {
		handleServiceErrors(w, err)
		return
	}

	_ = writeJSON(w, http.StatusOK, userToResponse(user))
}