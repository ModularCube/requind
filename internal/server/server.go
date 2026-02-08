package server

import (
	"context"

	"github.com/go-chi/chi/v5"

	"github.com/ModularCube/requind/internal/config"
	"github.com/ModularCube/requind/internal/internal/api"
)

type Server struct {
	cfg      *config.DaemonConfig
	router   chi.Router
	handlers api.StrictServerInterface
}

func New(cfg *config.DaemonConfig, handlers api.StrictServerInterface) *Server {
	return &Server{
		cfg:      cfg,
		handlers: handlers,
	}
}

func (s *Server) Start(ctx context.Context) error {
	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	return nil
}
