package main

import (
	"context"
	"log"
	"net/http"

	"portfolio-rebalancer/internal/handlers"
	"portfolio-rebalancer/internal/kafka"
	"portfolio-rebalancer/internal/storage"
)

func main() {

	// Initializing elasticsearch
	if err := storage.InitElastic(); err != nil {
		log.Fatalf("Failed to initialize Elasticsearch: %v", err)
	}

	// Initializing Kafka
	if err := kafka.InitKafka(); err != nil {
		log.Fatalf("Failed to initialize Kafka: %v", err)
	}

	// Start consuming rebalance messages
	err := kafka.ConsumeMessage(context.Background(), handlers.ProcessRebalanceMessage)
	if err != nil {
		log.Fatalf("Failed to start Kafka consumer: %v", err)
	}

	http.HandleFunc("/portfolio", handlers.HandlePortfolio)
	http.HandleFunc("/portfolios", handlers.HandleListPortfolios)
	http.HandleFunc("/rebalance", handlers.HandleRebalance)
	http.HandleFunc("/rebalances", handlers.HandleListReBalance)

	log.Println("Server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
