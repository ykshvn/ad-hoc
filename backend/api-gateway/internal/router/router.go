package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/ykshvn/ad-hoc/api-gateway/internal/middleware"
	"github.com/ykshvn/ad-hoc/api-gateway/internal/proxy"
	"go.uber.org/zap"
)

// TODO: config
func NewRouter(log *zap.Logger) (*chi.Mux, error) {
	r := chi.NewRouter()

	// TODO: Middleware Chain
	// r.Use(middleware.Chain(
	// 	middleware.Recovery(l),
	// 	middleware.RequestID,
	// 	middleware.Logging(l),
	// 	middleware.CORS(cfg.Cors.AllowedOrigins),
	// 	// TODO: rate limiter
	// ))
	r.Use(middleware.CORS([]string{"http://localhost:4200"}))

	// CheckHeath
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status": "ok"}`))
	})

	// Proxy
	targetURL := "http://localhost:6970"
	httpProxy, err := proxy.NewHTTPProxy(log, targetURL)
	if err != nil {
		return nil, err
	}
	r.Route("/api", func(r chi.Router) {
		r.Handle("/*", httpProxy.ProxyHandler())
	})

	return r, nil
}
