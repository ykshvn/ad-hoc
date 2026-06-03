package app

import (
	"context"
	"net/http"

	"github.com/ykshvn/ad-hoc/api-gateway/internal/router"
	"github.com/ykshvn/ad-hoc/api-gateway/internal/server"
	"go.uber.org/zap"
)

func Run(ctx context.Context, log *zap.Logger) error {
	// cfg, err := config.Load()
	// if err != nil {
	// 	return err
	// }

	r, err := router.NewRouter(log)
	if err != nil {
		return err
	}
	srv := server.NewServer(r)

	go func() {
		<-ctx.Done()
		log.Info("Server is shutting down")
		srv.HTTPServer.Shutdown(ctx)
	}()

	log.Info("Starting server<З")
	if err := srv.Start(); err != nil && err != http.ErrServerClosed {
		return err
	}

	return nil
}
