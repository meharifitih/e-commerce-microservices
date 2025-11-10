package internal

import (
	"context"
	"e-commerce-microservices/account/models"
)

type Service interface {
	Register(ctx context.Context, name, email, password string) (string, error)
	Login(ctx context.Context, email, password string) (string, error)
	GetAccount(ctx context.Context, id string) (*models.Account, error)
	GetAccounts(ctx context.Context, skip uint64, take uint64) ([]*models.Account, error)
}

type accountService struct {
	repo Repository
}

func NewAccountService(repo Repository) Service {
	return &accountService{repo: repo}
}

func (s *accountService) Register(ctx context.Context, name, email, password string) (string, error) {

}

func (s *accountService) Login(ctx context.Context, email, password string) (string, error) {

}

func (s *accountService) GetAccount(ctx context.Context, id string) (*models.Account, error) {

}

func (s *accountService) GetAccounts(ctx context.Context, skip uint64, take uint64) ([]*models.Account, error) {

}
