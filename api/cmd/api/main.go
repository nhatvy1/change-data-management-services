package main

import (
	"CDMS/internal/config"
	"CDMS/internal/router"
	"fmt"
	"log"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	r := router.NewRouter()

	r.Run(fmt.Sprintf(":%d", cfg.AppPort)) // Start the server on the configured port
}
