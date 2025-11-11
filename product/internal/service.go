package internal

import (
	"context"
	"e-commerce-microservices/product/models"

	"github.com/IBM/sarama"
	"github.com/google/uuid"
)

type Service interface {
	PostProduct(ctx context.Context, name, description string, price float64, accountID uuid.UUID) (*models.Product, error)
	GetProduct(ctx context.Context, id uuid.UUID) (*models.Product, error)
	GetProducts(ctx context.Context, skip, take uint64) ([]*models.Product, error)
	GetProductsWithIDs(ctx context.Context, skip, take uint64, ids []uuid.UUID) ([]*models.Product, error)
	SearchProducts(ctx context.Context, query string, skip, take uint64) ([]*models.Product, error)
	UpdateProduct(ctx context.Context, id uuid.UUID, name, description string, price float64, accountId uuid.UUID) (*models.Product, error)
	DeleteProduct(ctx context.Context, productID, accountID uuid.UUID) error
	GetProducer() sarama.AsyncProducer
}

type productService struct {
	repo     Repository
	producer sarama.AsyncProducer
}

func NewProductService(repo Repository, producer sarama.AsyncProducer) Service {
	return &productService{
		repo:     repo,
		producer: producer,
	}
}

func (service *productService) PostProduct(ctx context.Context, name, description string, price float64, accountID uuid.UUID) (*models.Product, error) {
	product := models.Product{
		Name:        name,
		Description: description,
		Price:       price,
		AccountId:   accountID.String(),
	}

	err:=service.repo.PutProduct(ctx, &product)
	if err!=nil{
		return nil, err
	}

	return &product, nil
}

func (service *productService) GetProduct(ctx context.Context, id uuid.UUID) (*models.Product, error)

func (service *productService) GetProducts(ctx context.Context, skip, take uint64) ([]*models.Product, error)

func (service *productService) GetProductsWithIDs(ctx context.Context, skip, take uint64, ids []uuid.UUID) ([]*models.Product, error)

func (service *productService) SearchProducts(ctx context.Context, query string, skip, take uint64) ([]*models.Product, error)

func (service *productService) UpdateProduct(ctx context.Context, id uuid.UUID, name, description string, price float64, accountId uuid.UUID) (*models.Product, error)

func (service *productService) DeleteProduct(ctx context.Context, productID, accountID uuid.UUID) error

func (service *productService) GetProducer() sarama.AsyncProducer {
	return service.producer
}
