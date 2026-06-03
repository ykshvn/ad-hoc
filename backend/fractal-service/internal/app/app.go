package app

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/ykshvn/ad-hoc/fractal-service/internal/handlers"
	"github.com/ykshvn/ad-hoc/fractal-service/internal/server"
	"go.uber.org/zap"
)

func Run(ctx context.Context, log *zap.Logger) error {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Post("/graph/generate", handlers.GenerateGraph)
	r.Get("/graph/normalized", handlers.GetNormalizedGraph)

	port := 6970
	srv := server.NewServer(r, ":6970")

	go func() {
		<-ctx.Done()
		log.Info("Server is shutting down")
		srv.Shutdown(ctx)
	}()

	log.Info("Graph Service starting on port", zap.Int("port", port))
	if err := srv.Start(); err != nil && err != http.ErrServerClosed {
		return err
	}

	return nil
}
