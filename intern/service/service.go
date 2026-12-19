package service

import (
	"context"
	"fraud-detector/intern/domain"
)

type Repository interface{}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateTransaction(
	ctx context.Context,
	userID, amount int64,
	transType, merchant, currency, country, status string) (int64, error) {
	if userID < 1 {
		return 0, domain.ErrNegativeUserID
	}
	if amount < 0 {
		return 0, domain.ErrNegativeAmount
	}
	return 0, nil
}
