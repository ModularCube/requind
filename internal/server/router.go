package server

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/ModularCube/requind/internal/internal/api"
)

func (s *Server) setupRouter() {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Mount OpenAPI handlers
	api.HandlerFromMux(api.NewStrictHandler(s.handlers, nil), r)

	s.router = r
}
