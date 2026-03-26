package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"portfolio-rebalancer/internal/kafka"
	"portfolio-rebalancer/internal/models"
	"portfolio-rebalancer/internal/services"
	"portfolio-rebalancer/internal/storage"

	kafkago "github.com/segmentio/kafka-go"
)

// HandlePortfolio handles new portfolio creation requests (feel free to update the request parameter/model)
// Sample Request (POST /portfolio):
//
//	{
//	    "user_id": "1",
//	    "allocation": {"stocks": 60, "bonds": 30, "gold": 10}
//	}
func HandlePortfolio(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var p models.Portfolio
	err := json.NewDecoder(r.Body).Decode(&p)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	err = storage.SavePortfolio(context.Background(), p)
	if err != nil {
		http.Error(w, "Failed to save portfolio: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(p)
}

// HandleListPortfolios returns all user portfolios
// Sample Request (GET /portfolios)
func HandleListPortfolios(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	portfolios, err := storage.GetAllPortfolios(context.Background())
	if err != nil {
		http.Error(w, "Failed to fetch portfolios: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(portfolios)
}

// HandleRebalance handles portfolio rebalance requests from 3rd party provider (feel free to update the request parameter/model)
// Sample Request (POST /rebalance):
//
//	{
//	    "user_id": "1",
//	    "new_allocation": {"stocks": 70, "bonds": 20, "gold": 10}
//	}
func HandleRebalance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.UpdatedPortfolio
	json.NewDecoder(r.Body).Decode(&req)

	log.Println("HandleRebalance==", req)

	payload, err := json.Marshal(req)
	if err == nil {
		err = kafka.PublishMessage(context.Background(), payload)
		if err != nil {
			log.Printf("Failed to publish to kafka: %v", err)
			http.Error(w, "Failed to process request", http.StatusInternalServerError)
			return
		}
	} else {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]string{"status": "accepted"})
}

func HandleListReBalance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	transactions, err := storage.GetAllTransactions(context.Background())
	if err != nil {
		http.Error(w, "Failed to fetch transactions: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(transactions)
}

func ProcessRebalanceMessage(msg kafkago.Message) {
	var req models.UpdatedPortfolio
	err := json.Unmarshal(msg.Value, &req)
	if err != nil {
		log.Printf("Failed to parse kafka message: %v", err)
		return
	}

	ctx := context.Background()
	originalPortfolio, err := storage.GetPortfolio(ctx, req.UserID)
	if err != nil {
		log.Printf("Failed to fetch original portfolio for user %s: %v", req.UserID, err)
		return
	}

	transactions := services.CalculateRebalance(req.UserID, req.NewAllocation, originalPortfolio.Allocation)

	if len(transactions) > 0 {
		err = storage.SaveTransactions(ctx, transactions)
		if err != nil {
			log.Printf("Failed to save transactions: %v", err)
		}
	} else {
		log.Printf("No transactions needed for user %s", req.UserID)
	}
}
