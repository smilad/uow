package router

import (
	"log/slog"
	"net/http"

	"github.com/miladsoleymani/uow/internal/delivery/http/handler"
	"github.com/miladsoleymani/uow/internal/delivery/http/middleware"
)

func New(
	userHandler *handler.UserHandler,
	orderHandler *handler.OrderHandler,
	logger *slog.Logger,
) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /users", userHandler.Create)
	mux.HandleFunc("GET /users/{id}", userHandler.Get)
	mux.HandleFunc("POST /orders", orderHandler.Place)
	mux.HandleFunc("GET /orders/{id}", orderHandler.Get)

	return middleware.Logging(logger)(mux)
}
