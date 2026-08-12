package model

import (
	"encoding/json"
	"time"
)

const dateLayout = "2006-01-02"

type Transaction struct {
	ID          string
	Date        time.Time
	Description string
	Category    string
	Amount      Money
}

type Subscription struct {
	Name           string
	Category       string
	Amount         Money
	StartedAt      time.Time
	IntervalMonths int
}

func (t *Transaction) UnmarshalJSON(data []byte) error {
	var raw struct {
		ID          string  `json:"id"`
		Date        string  `json:"date"`
		Description string  `json:"description"`
		Category    string  `json:"category"`
		Amount      float64 `json:"amount"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	parsed, err := time.Parse(dateLayout, raw.Date)
	if err != nil {
		return err
	}

	t.ID = raw.ID
	t.Date = parsed
	t.Description = raw.Description
	t.Category = raw.Category
	t.Amount = NewMoney(raw.Amount)
	return nil
}

func (s *Subscription) UnmarshalJSON(data []byte) error {
	var raw struct {
		Name           string  `json:"name"`
		Category       string  `json:"category"`
		Amount         float64 `json:"amount"`
		StartedAt      string  `json:"started_at"`
		IntervalMonths int     `json:"interval_months"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	parsed, err := time.Parse(dateLayout, raw.StartedAt)
	if err != nil {
		return err
	}

	s.Name = raw.Name
	s.Category = raw.Category
	s.Amount = NewMoney(raw.Amount)
	s.StartedAt = parsed
	s.IntervalMonths = raw.IntervalMonths
	if s.IntervalMonths <= 0 {
		s.IntervalMonths = 1
	}
	return nil
}
