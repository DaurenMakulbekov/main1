package rabbitmq

import (
	"context"
	"fmt"
	"log"
	"ride/internal/infrastructure/config"

	amqp "github.com/rabbitmq/amqp091-go"
)

type rabbitmq struct {
	Conn      *amqp.Connection
	Channel   *amqp.Channel
	url       string
	ctx       context.Context
	ctxCansel context.CancelFunc
}

func NewRabbitMQRepository(config *config.RabbitMQ, ctxMain context.Context) *rabbitmq {
	ctx, ctxCansel := context.WithCancel(ctxMain)
	var url = fmt.Sprintf("amqp://%s:%s@%s:%s/", config.User, config.Password, config.Host, config.Port)

	conn, err := amqp.Dial(url)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a channel: %v", err)
	}

	return &rabbitmq{
		Conn:      conn,
		Channel:   ch,
		url:       url,
		ctx:       ctx,
		ctxCansel: ctxCansel,
	}
}
