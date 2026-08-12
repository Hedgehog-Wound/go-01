package store

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/Hedgehog-Wound/go-01/internal/model"
)

func LoadTransactions(path string) ([]model.Transaction, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var transactions []model.Transaction
	if err := json.Unmarshal(data, &transactions); err != nil {
		return nil, fmt.Errorf("parse JSON: %w", err)
	}
	return transactions, nil
}

func LoadSubscriptions(path string) ([]model.Subscription, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var subscriptions []model.Subscription
	if err := json.Unmarshal(data, &subscriptions); err != nil {
		return nil, fmt.Errorf("parse JSON: %w", err)
	}
	return subscriptions, nil
}
