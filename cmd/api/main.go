package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	pgadapter "github.com/miladsoleymani/uow/internal/adapter/postgres"
	"github.com/miladsoleymani/uow/internal/config"
	"github.com/miladsoleymani/uow/internal/delivery/http/handler"
	"github.com/miladsoleymani/uow/internal/delivery/http/router"
	pgrepo "github.com/miladsoleymani/uow/internal/repository/postgres"
	"github.com/miladsoleymani/uow/internal/usecase/service"
	"github.com/miladsoleymani/uow/pkg/logger"
)

func main() {
	ctx := context.Background()
	cfg := config.Default()
	slog := logger.New()

	// --- postgres cluster (primary + replicas) ---
	cluster, err := pgadapter.NewCluster(ctx, cfg.Database.PrimaryDSN, cfg.Database.ReplicaDSNs)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer cluster.Close()

	if err := pgadapter.Migrate(ctx, cluster.Primary()); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	// --- repositories: writes → primary, reads → replica ---
	userWriteRepo := pgrepo.NewUserRepository(cluster.Primary())
	userReadRepo := pgrepo.NewUserRepository(cluster.Replica())
	orderReadRepo := pgrepo.NewOrderRepository(cluster.Replica())
	uow := pgrepo.NewUoW(cluster.Primary())

	// --- services ---
	userCmd := service.NewUserCommandService(userWriteRepo)
	userQuery := service.NewUserQueryService(userReadRepo)
	orderCmd := service.NewOrderCommandService(uow)
	orderQuery := service.NewOrderQueryService(orderReadRepo)

	// --- delivery ---
	userHandler := handler.NewUserHandler(userCmd, userQuery)
	orderHandler := handler.NewOrderHandler(orderCmd, orderQuery)

	r := router.New(userHandler, orderHandler, slog)

	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	slog.Info("server starting", "addr", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}
