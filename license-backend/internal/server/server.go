package server

import (
	"styx-backend/internal/db"
	"styx-backend/internal/service"

	"github.com/go-chi/chi"
)

type Server struct {
	internal *service.Service
}

func New() *Server {
	db := db.New()
	s := service.New(db)
	return &Server{internal: s}
}

func (s *Server) Run() error {
	r := chi.NewRouter()

	r.Route("/api", func(r chi.Router) {
		r.Post("/register", s.HandleRegister)
	})

	return nil
}
