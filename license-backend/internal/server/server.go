package server

import (
	"fmt"
	"net/http"
	"styx-backend/internal/auth"
	"styx-backend/internal/db"
	"styx-backend/internal/service"

	"github.com/go-chi/chi"
)

type Server struct {
	internal *service.Service
}

func New() (*Server, error) {
	db, err := db.New()
	if err != nil {
		return nil, err
	}

	a := auth.New()

	s := service.New(db, a)
	return &Server{internal: s}, nil
}

func (s *Server) Run() error {
	r := chi.NewRouter()

	r.Route("/rest", func(r chi.Router) {
		r.Post("/user/register", s.HandleRegister)
		r.Post("/user/builder/generate", s.HandleBuilder)

		r.Post("/admin/login", s.HandleLogin)
		r.Post("/admin/user/create", s.HandleCreateUser)
	})

	fmt.Println("[*] Listening on 0.0.0.0:8081")
	return http.ListenAndServe("0.0.0.0:8081", r)
}
