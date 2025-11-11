package internal

import (
	"context"
	"e-commerce-microservices/pkg/kafka"
	"e-commerce-microservices/product/models"
	"log"

	"github.com/IBM/sarama"
)

type Service interface {
	PostProduct(ctx context.Context, name, description string, price float64, accountID string) (*models.Product, error)
	GetProduct(ctx context.Context, id string) (*models.Product, error)
	GetProducts(ctx context.Context, skip, take uint64) ([]*models.Product, error)
	GetProductsWithIDs(ctx context.Context, skip, take uint64, ids []string) ([]*models.Product, error)
	SearchProducts(ctx context.Context, query string, skip, take uint64) ([]*models.Product, error)
	UpdateProduct(ctx context.Context, id string, name, description string, price float64, accountId string) (*models.Product, error)
	DeleteProduct(ctx context.Context, productID, accountID string) error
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

func (service *productService) PostProduct(ctx context.Context, name, description string, price float64, accountID string) (*models.Product, error) {
	product := models.Product{
		Name:        name,
		Description: description,
		Price:       price,
		AccountId:   accountID,
	}

	err := service.repo.PutProduct(ctx, &product)
	if err != nil {
		return nil, err
	}

	go func() {
		err = kafka.SendMessageToRecommender(service, models.Event{
			Type: "product_created",
			Data: models.EventData{
				ID:          &product.ID,
				Name:        &product.Name,
				Description: &product.Description,
				Price:       &product.Price,
				AccountId:   &product.AccountId,
			},
		}, "product_events")
		if err != nil {
			log.Println("Failed to send event to recommendation service:", err)
		}
	}()

	return &product, nil
}

func (service *productService) GetProduct(ctx context.Context, id string) (*models.Product, error)

func (service *productService) GetProducts(ctx context.Context, skip, take uint64) ([]*models.Product, error)

func (service *productService) GetProductsWithIDs(ctx context.Context, skip, take uint64, ids []string) ([]*models.Product, error)

func (service *productService) SearchProducts(ctx context.Context, query string, skip, take uint64) ([]*models.Product, error)

func (service *productService) UpdateProduct(ctx context.Context, id string, name, description string, price float64, accountId string) (*models.Product, error)

func (service *productService) DeleteProduct(ctx context.Context, productID, accountID string) error

func (service *productService) GetProducer() sarama.AsyncProducer {
	return service.producer
}
