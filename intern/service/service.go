package service

import "context"

type Repository interface{}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateTransaction(ctx context.Context, userID, amount int64, merchant,currency, country, status string, )


type text not null check (type in('payment','transfer','top-up','refund','withdrawal')),
    user_id bigint not null references users(id),
    merchant text,
    amount_minor bigint not null,
    currency varchar(3) not null,
    country varchar(30),
    status text not null check(status in('recieved','failed','processing','processe