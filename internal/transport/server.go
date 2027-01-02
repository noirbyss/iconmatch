package transport

import (
	"fmt"
	"log"
	"net/http"
)

type Service interface{}

type Server struct {
	cfg *Config
	svc Service
}

func NewServer(cfg *Config, service Service) (*Server, error) {
	if service == nil {
		return nil, fmt.Errorf("service is not valid")
	}

	return &Server{
		cfg: cfg,
		svc: service,
	}, nil
}

func (s *Server) Run() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /match", s.handler)

	srv := &http.Server{
		Addr:         s.cfg.Addr,
		Handler:      mux,
		ReadTimeout:  s.cfg.ReadTimeout,
		WriteTimeout: s.cfg.WriteTimeout,
	}

	log.Fatal(srv.ListenAndServe())
}
