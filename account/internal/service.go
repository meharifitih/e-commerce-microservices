package internal

import (
	"context"
	"e-commerce-microservices/account/models"
	"e-commerce-microservices/pkg/auth"
	"e-commerce-microservices/pkg/crypt"
	"errors"

	"github.com/google/uuid"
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
	_, err := s.repo.GetAccountByEmail(ctx, email)
	if err == nil {
		return "", errors.New("account already exists")
	}

	hashedPassword, err := crypt.HashPassword(password)
	if err != nil {
		return "", err
	}

	acc := models.Account{
		Name:     name,
		Email:    email,
		Password: hashedPassword,
	}

	account, err := s.repo.PutAccount(ctx, acc)
	if err != nil {
		return "", err
	}

	token, err := auth.GenerateToken(account.ID)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (s *accountService) Login(ctx context.Context, email, password string) (string, error) {
	account, err := s.repo.GetAccountByEmail(ctx, email)
	if err != nil {
		return "", err
	}

	err = crypt.ComparePassword(password, account.Password)
	if err != nil {
		return "", err
	}

	token, err := auth.GenerateToken(account.ID)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (s *accountService) GetAccount(ctx context.Context, id string) (*models.Account, error) {
	idUUID, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}

	account, err := s.repo.GetAccountByID(ctx, idUUID)
	if err != nil {
		return nil, err
	}

	return account, nil
}

func (s *accountService) GetAccounts(ctx context.Context, skip uint64, take uint64) ([]*models.Account, error) {
	if take > 100 || (skip == 0 && take == 0) {
		take = 100
	}

	accounts, err := s.repo.ListAccount(ctx, int64(skip), int64(take))
	if err != nil {
		return nil, err
	}

	return accounts, nil
}
