package model

import (
	"encoding/json"
	"time"
)

// Valuation represents a persisted valuation run for a user, ticker and model.
type Valuation struct {
	ID          int64           `json:"id"`
	UserID      int64           `json:"user_id"`
	Ticker      string          `json:"ticker"`
	ModelType   string          `json:"model_type"`
	Shared      json.RawMessage `json:"shared"`
	Assumptions json.RawMessage `json:"assumptions"`
	UpdatedAt   time.Time       `json:"updated_at"`
	CreatedAt   time.Time       `json:"created_at"`
}
