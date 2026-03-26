package services

import (
	"portfolio-rebalancer/internal/models"
)

func CalculateRebalance(userID string, updatedAllocation, currentAllocation map[string]float64) []models.RebalanceTransaction {
	var result []models.RebalanceTransaction

	for asset, currentAlloc := range currentAllocation {
		updatedAlloc, exists := updatedAllocation[asset]
		if !exists {
			updatedAlloc = 0
		}

		diff := updatedAlloc - currentAlloc
		if diff > 0 {
			result = append(result, models.RebalanceTransaction{
				UserID:           userID,
				Action:           "SELL",
				Asset:            asset,
				RebalancePercent: diff,
			})
		} else if diff < 0 {
			result = append(result, models.RebalanceTransaction{
				UserID:           userID,
				Action:           "BUY",
				Asset:            asset,
				RebalancePercent: -diff,
			})
		}
	}

	for asset, updatedAlloc := range updatedAllocation {
		if _, exists := currentAllocation[asset]; !exists && updatedAlloc > 0 {
			result = append(result, models.RebalanceTransaction{
				UserID:           userID,
				Action:           "SELL",
				Asset:            asset,
				RebalancePercent: updatedAlloc,
			})
		}
	}

	return result
}
