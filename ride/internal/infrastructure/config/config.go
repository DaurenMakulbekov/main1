package config

import (
	"os"
)

type DB struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

type RabbitMQ struct {
	Host     string
	Port     string
	User     string
	Password string
}

type Websocket struct {
	Port string
}

type Services struct {
	RideService           string
	DriverLocationService string
	AdminService          string
}

type AppConfig struct {
	DB        *DB
	RabbitMQ  *RabbitMQ
	Websocket *Websocket
	Services  *Services
}

func NewDB() *DB {
	db := &DB{
		Host:     os.Getenv("DB_HOST"),
		Port:     os.Getenv("DB_PORT"),
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		Name:     os.Getenv("DB_NAME"),
	}

	return db
}

func NewRabbitMQ() *RabbitMQ {
	config := &RabbitMQ{
		Host:     os.Getenv("RABBITMQ_HOST"),
		Port:     os.Getenv("RABBITMQ_PORT"),
		User:     os.Getenv("RABBITMQ_USER"),
		Password: os.Getenv("RABBITMQ_PASSWORD"),
	}

	return config
}

func NewWebsocket() *Websocket {
	var websocket = &Websocket{
		Port: os.Getenv("WEBSOCKET_PORT"),
	}

	return websocket
}

func NewServices() *Services {
	var services = &Services{
		RideService:           os.Getenv("RIDE_SERVICE_PORT"),
		DriverLocationService: os.Getenv("DRIVER_LOCATION_SERVICE_PORT"),
		AdminService:          os.Getenv("ADMIN_SERVICE_PORT"),
	}

	return services
}

func NewAppConfig() *AppConfig {
	config := &AppConfig{
		DB:        NewDB(),
		RabbitMQ:  NewRabbitMQ(),
		Websocket: NewWebsocket(),
		Services:  NewServices(),
	}

	return config
}
