package app

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"ride/internal/adapters/handlers"
	"ride/internal/adapters/repositories/postgres"
	"ride/internal/adapters/repositories/rabbitmq"
	"ride/internal/core/services"
	"ride/internal/infrastructure/config"
	"syscall"
	"time"
)

func Run(config *config.AppConfig) {
	ctx := context.Background()

	db, err := postgres.ConnectDB(config.DB)
	if err != nil {
		log.Fatal("Unable to connect to database")
	}

	var rideRepository = postgres.NewRideRepository(db)
	var rabbitmq = rabbitmq.NewRabbitMQRepository(config.RabbitMQ, ctx)
	var service = services.NewService(rideRepository, rabbitmq, ctx)
	var handler = handlers.NewHandler(service)

	server := &http.Server{
		Addr:    ":3000",
		Handler: handler.Routes(),
	}

	signalCtx, signalCtxStop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT, syscall.SIGTSTP)
	defer signalCtxStop()

	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Listen and serve returned error: %v", err)
		}
	}()

	<-signalCtx.Done()

	log.Println("Shutting down server...")
	time.Sleep(5 * time.Second)

	//rideService.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Error during shutdown: %v\n", err)
	}

	log.Println("Server shutdown complete")
}
