package main

import (
	"log"
	"monozukuri-factory-sim/internal/api"
)

func main() {
	router := api.NewRouter()

	log.Println("🚀 Server started at http://localhost:8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
