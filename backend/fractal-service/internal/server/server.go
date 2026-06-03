package server

import (
	"context"
	"net/http"
	"time"
)

type Server struct {
	HTTPServer *http.Server
}

func NewServer(handler http.Handler, addr string) *Server {
	return &Server{
		HTTPServer: &http.Server{
			Addr:         addr,
			Handler:      handler,
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 15 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
	}
}

func (s *Server) Start() error {
	return s.HTTPServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.HTTPServer.Shutdown(ctx)
}
