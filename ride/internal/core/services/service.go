package services

import (
	"context"
	"ride/internal/core/ports"
)

type service struct {
	rideRepository ports.RideRepository
	rabbitmq       ports.RabbitMQRepository
	ctx            context.Context
	ctxCansel      context.CancelFunc
}

func NewService(rideRepo ports.RideRepository, rabbitmq ports.RabbitMQRepository, ctxMain context.Context) *service {
	ctx, ctxCansel := context.WithCancel(ctxMain)

	return &service{
		rideRepository: rideRepo,
		rabbitmq:       rabbitmq,
		ctx:            ctx,
		ctxCansel:      ctxCansel,
	}
}
