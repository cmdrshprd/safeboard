package core_http_server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	core_logger "safeboard/internal/core/logger"
	core_http_middleware "safeboard/internal/core/transport/http/middleware"

	"go.uber.org/zap"
)

// HTTPServer инкапсулирует мультиплексор маршрутов, конфигурацию и глобальные middleware.
type HTTPServer struct {
	mux        *http.ServeMux
	config     Config
	log        *core_logger.Logger
	middleware []core_http_middleware.Middleware
}

// NewHTTPServer создаёт новый экземпляр HTTP-сервера с заданным логгером и набором middleware.
func NewHTTPServer(
	config Config,
	log *core_logger.Logger,
	middleware ...core_http_middleware.Middleware,
) *HTTPServer {
	return &HTTPServer{
		mux:        http.NewServeMux(),
		config:     config,
		log:        log,
		middleware: middleware,
	}
}

// RegisterRoutes регистрирует список маршрутов в мультиплексоре.
func (h *HTTPServer) RegisterRoutes(routes ...Route) {
	for _, route := range routes {
		pattern := fmt.Sprintf("%s %s", route.Method, route.Path)
		h.mux.Handle(pattern, route.Handler)
	}
}

// Run запускает прослушивание входящих HTTP-соединений и обеспечивает Graceful Shutdown
// при отмене переданного контекста ctx.
func (h *HTTPServer) Run(ctx context.Context) error {
	mux := core_http_middleware.ChainMiddleware(h.mux, h.middleware...)

	server := &http.Server{
		Addr:    h.config.Addr,
		Handler: mux,
	}
	ch := make(chan error, 1)

	go func() {
		defer close(ch)

		h.log.Warn("start HTTP server", zap.String("addr", h.config.Addr))

		err := server.ListenAndServe()

		if !errors.Is(err, http.ErrServerClosed) {
			ch <- err
		}
	}()

	select {
	case err := <-ch:
		if err != nil {
			return fmt.Errorf("listen and serve: %w", err)
		}
	case <-ctx.Done():
		h.log.Warn("shutdown HTTP server...")

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			h.config.ShutdownTimeout,
		)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return fmt.Errorf("shutdown HTTP server: %w", err)
		}
		h.log.Warn("HTTP server stopped")
	}
	return nil
}
