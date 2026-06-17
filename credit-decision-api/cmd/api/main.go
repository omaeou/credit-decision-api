package main

import (
	"log"

	"credit-decision-api/internal/rules"
	"credit-decision-api/internal/transport"
)

func main() {
	engine := rules.NewEngine(
		&rules.AgeRule{},
		&rules.DTIRule{},
	)

	handler := transport.NewHandler(engine)
	router := handler.InitRoutes()

	log.Println("Starting Credit Decision API on port 8080...")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}