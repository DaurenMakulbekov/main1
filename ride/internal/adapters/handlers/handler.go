package handlers

import (
	"ride/internal/core/ports"
)

type handler struct {
	service ports.Service
}

func NewHandler(service ports.Service) *handler {
	return &handler{
		service: service,
	}
}
