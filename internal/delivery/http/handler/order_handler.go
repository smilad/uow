package handler

import (
	"encoding/json"
	"net/http"

	httpdto "github.com/miladsoleymani/uow/internal/delivery/http/dto"
	"github.com/miladsoleymani/uow/internal/usecase/dto"
	"github.com/miladsoleymani/uow/internal/usecase/port"
)

type OrderHandler struct {
	cmd   port.OrderCommandService
	query port.OrderQueryService
}

func NewOrderHandler(cmd port.OrderCommandService, query port.OrderQueryService) *OrderHandler {
	return &OrderHandler{cmd: cmd, query: query}
}

func (h *OrderHandler) Place(w http.ResponseWriter, r *http.Request) {
	var req httpdto.PlaceOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var items []dto.OrderItemInput
	for _, i := range req.Items {
		items = append(items, dto.OrderItemInput{
			ProductID: i.ProductID,
			Name:      i.Name,
			Quantity:  i.Quantity,
			Price:     i.Price,
			Currency:  i.Currency,
		})
	}
	out, err := h.cmd.Place(r.Context(), dto.PlaceOrderInput{
		ID:     req.ID,
		UserID: req.UserID,
		Items:  items,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(httpdto.OrderResponse{
		ID:          out.ID,
		UserID:      out.UserID,
		TotalAmount: out.TotalAmount,
		Currency:    out.Currency,
		Status:      out.Status,
		CreatedAt:   out.CreatedAt,
	})
}

func (h *OrderHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	out, err := h.query.GetByID(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(httpdto.OrderResponse{
		ID:          out.ID,
		UserID:      out.UserID,
		TotalAmount: out.TotalAmount,
		Currency:    out.Currency,
		Status:      out.Status,
		CreatedAt:   out.CreatedAt,
	})
}
