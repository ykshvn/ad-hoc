package server

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Server struct {
	HTTPServer *http.Server
}

func NewServer(r *chi.Mux) *Server {
	// TODO: add config
	return &Server{
		HTTPServer: &http.Server{
			Addr:    ":" + fmt.Sprintf("%d", 6969),
			Handler: r,
		},
	}
}

func (s *Server) Start() error {
	return s.HTTPServer.ListenAndServe()
}
