package main

import (
	"fmt"
	"go-ecom-app/config"
	"go-ecom-app/internal/api"
	"log"
)

func main() {
	fmt.Println("Hello, World!")

	cfg, err := config.SetupEnv()

	if err != nil {
		log.Fatalf("Error setting up config: %v\n", err)
	}

	log.Default().Println("Starting server on port:", cfg.ServerPort)

	api.StartServer(cfg)

}
