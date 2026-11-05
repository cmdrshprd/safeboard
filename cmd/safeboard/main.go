package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	core_logger "safeboard/internal/core/logger"
	core_postgres_pool "safeboard/internal/core/repository/postgres/pool"
	core_http_middleware "safeboard/internal/core/transport/http/middleware"
	core_http_server "safeboard/internal/core/transport/http/server"
	threat_postgres_repository "safeboard/internal/features/threats/repository/postgres"
	threats_service "safeboard/internal/features/threats/service"
	threats_transport_http "safeboard/internal/features/threats/transport/http"
	"syscall"

	"go.uber.org/zap"
)

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	logger, err := core_logger.NewLogger(core_logger.NewConfigMust())
	if err != nil {
		fmt.Println("failed to init application logger:", err)
		os.Exit(1)
	}
	defer logger.Close()

	logger.Debug("initializing postgres connection pool")
	pool, err := core_postgres_pool.NewConnectionPool(
		ctx,
		core_postgres_pool.NewConfigMust(),
	)
	if err != nil {
		logger.Fatal("failed to init postgres connection pool", zap.Error(err))
	}
	defer pool.Close()

	logger.Debug("initializing feature", zap.String("feature", "threats"))
	threatsRepository := threat_postgres_repository.NewThreatRepository(pool)
	threatsService := threats_service.NewThreatService(threatsRepository)
	threatsTransportHTTP := threats_transport_http.NewThreatsHTTPHandler(threatsService)

	logger.Debug("initializing HTTP server")
	httpServer := core_http_server.NewHTTPServer(
		core_http_server.NewConfigMust(),
		logger,
		core_http_middleware.RequestID(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Panic(),
		core_http_middleware.Trace(),
	)
	httpServer.RegisterRoutes(threatsTransportHTTP.Routes()...)

	if err := httpServer.Run(ctx); err != nil {
		logger.Error("HTTP server run error", zap.Error(err))
	}
}
