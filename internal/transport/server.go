package transport

import (
	"fmt"
	"time"
)

type Service interface{}

type Server struct {
	Addr         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	MaxBodySize  int64

	svc Service
}

func NewServer(cfg *Config, service Service) (*Server, error) {
	if !cfg.isValid() {
		return nil, fmt.Errorf("invalid 'Config'")
	}

	if service == nil {
		return nil, fmt.Errorf("service is not valid")
	}

	return &Server{
		Addr:         cfg.Addr,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		MaxBodySize:  cfg.MaxBodySize,

		svc: service,
	}, nil
}
