package main

import (
	"ride/internal/app"
	"ride/internal/infrastructure/config"
)

func main() {
	var config = config.NewAppConfig()

	app.Run(config)
}
