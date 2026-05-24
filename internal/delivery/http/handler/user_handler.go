package handler

import (
	"encoding/json"
	"net/http"

	httpdto "github.com/miladsoleymani/uow/internal/delivery/http/dto"
	"github.com/miladsoleymani/uow/internal/usecase/dto"
	"github.com/miladsoleymani/uow/internal/usecase/port"
)

type UserHandler struct {
	cmd   port.UserCommandService
	query port.UserQueryService
}

func NewUserHandler(cmd port.UserCommandService, query port.UserQueryService) *UserHandler {
	return &UserHandler{cmd: cmd, query: query}
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req httpdto.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	out, err := h.cmd.Create(r.Context(), dto.CreateUserInput{
		ID:    req.ID,
		Name:  req.Name,
		Email: req.Email,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(httpdto.UserResponse{
		ID:        out.ID,
		Name:      out.Name,
		Email:     out.Email,
		CreatedAt: out.CreatedAt,
	})
}

func (h *UserHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	out, err := h.query.GetByID(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(httpdto.UserResponse{
		ID:        out.ID,
		Name:      out.Name,
		Email:     out.Email,
		CreatedAt: out.CreatedAt,
	})
}
