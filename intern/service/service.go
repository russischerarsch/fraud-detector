package service

import (
	"context"
	"fraud-detector/intern/domain"
)

type Repository interface {
	CreateTransaction(ctx context.Context, t domain.Transaction) (int64, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

const (
	recieved   = "recieved"
	failed     = "failed"
	processing = "processing"
	processed  = "processed"
)

func (s *Service) CreateTransaction(
	ctx context.Context,
	userID, amount int64,
	transType, merchant, currency, country string) (int64, error) {
	if userID < 1 {
		return 0, domain.ErrNegativeUserID
	}
	if amount < 0 {
		return 0, domain.ErrNegativeAmount
	}
	if currency == "" {
		return 0, domain.ErrEmptyCurrency
	}
	if transType == "" {
		return 0, domain.ErrEmptyType
	}
	transaction := domain.Transaction{
		UserID:   userID,
		Amount:   amount,
		Type:     transType,
		Merchant: merchant,
		Currency: currency,
		Country:  country,
		Status:   recieved,
	}
	id, err := s.repo.CreateTransaction(ctx, transaction)
	if err != nil {
		return 0, err
	}
	return id, nil
}
