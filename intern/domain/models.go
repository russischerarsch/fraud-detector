package domain

import "time"

type Transaction struct {
	ID        int64
	Type      string `json:"type"`
	UserID    int64  `json:"user_id"`
	Merchant  string `json:"merchant,omitempty"`
	Amount    int64  `json:"amount"`
	Currency  string `json:"currency"`
	Country   string `json:"country,omitempty"`
	Velocity  int
	Status    string
	CreatedAt time.Time
}
