package domain

import "time"

type Transaction struct {
	ID        int64
	Type      string
	UserID    int64
	Merchant  int64
	Amount    int64
	Currency  string
	Country   string
	Velocity  int
	Status    string
	CreatedAt time.Time
}
