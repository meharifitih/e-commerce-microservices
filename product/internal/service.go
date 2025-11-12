package internal

import (
	"context"
	"e-commerce-microservices/pkg/kafka"
	"e-commerce-microservices/product/models"
	"errors"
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

func (service *productService) GetProduct(ctx context.Context, id string) (*models.Product, error) {
	product, err := service.repo.GetProductByID(ctx, id)
	if err != nil {
		return nil, err
	}

	go func() {
		err = kafka.SendMessageToRecommender(service, models.Event{
			Type: "product_retrieved",
			Data: models.EventData{
				ID:        &product.ID,
				AccountId: &product.AccountId,
			},
		}, "interaction_events")
		if err != nil {
			log.Println("Failed to send event to recommendation service:", err)
		}
	}()

	return product, nil
}

func (service *productService) GetProducts(ctx context.Context, skip, take uint64) ([]*models.Product, error) {
	return service.repo.ListProducts(ctx, skip, take)
}

func (service *productService) GetProductsWithIDs(ctx context.Context, skip, take uint64, ids []string) ([]*models.Product, error) {
	return service.repo.ListProductsWithIDs(ctx, ids)
}

func (service *productService) SearchProducts(ctx context.Context, query string, skip, take uint64) ([]*models.Product, error) {
	return service.repo.SearchProducts(ctx, query, skip, take)
}

func (service *productService) UpdateProduct(ctx context.Context, id string, name, description string,
	price float64, accountId string) (*models.Product, error) {
	product, err := service.repo.GetProductByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if product.AccountId != accountId {
		return nil, errors.New("Unauthorized")
	}

	updateProduct := &models.Product{
		ID:          id,
		Name:        name,
		Description: description,
		Price:       price,
		AccountId:   accountId,
	}

	err = service.repo.UpdateProduct(ctx, updateProduct)
	if err != nil {
		return nil, err
	}

	go func() {
		err = kafka.SendMessageToRecommender(service, models.Event{
			Type: "product_updated",
			Data: models.EventData{
				ID:          new(string),
				Name:        new(string),
				Description: new(string),
				Price:       new(float64),
				AccountId:   new(string),
			},
		}, "product_events")
	}()

	return updateProduct, nil
}

func (service *productService) DeleteProduct(ctx context.Context, productID, accountID string) error {
	product, err := service.repo.GetProductByID(ctx, productID)
	if err != nil {
		return nil
	}

	if product.AccountId != accountID {
		return errors.New("Unauthorized")
	}

	go func() {
		err = kafka.SendMessageToRecommender(service, models.Event{
			Type: "product_deleted",
			Data: models.EventData{
				ID: &productID,
			},
		}, "product_events")
		if err != nil {
			log.Println("Failed to send event to recommend service:", err)
		}
	}()

	return service.repo.DeleteProduct(ctx, productID)
}

func (service *productService) GetProducer() sarama.AsyncProducer {
	return service.producer
}
