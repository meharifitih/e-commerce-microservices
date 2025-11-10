package internal

import (
	"context"
	"e-commerce-microservices/account/models"
	"log"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type postgresRepository struct {
	db *gorm.DB
}

type Repository interface {
	Close()
	PutAccount(ctx context.Context, a models.Account) (*models.Account, error)
	GetAccountByEmail(ctx context.Context, email string) (*models.Account, error)
	GetAccountByID(ctx context.Context, id uuid.UUID) (*models.Account, error)
	ListAccount(ctx context.Context, skip, take int64) ([]*models.Account, error)
}

func NewPostgresRepository(db *gorm.DB) (Repository, error) {
	sqlDb, err := db.DB()
	if err != nil {
		return nil, err
	}

	err = sqlDb.Ping()
	if err != nil {
		return nil, err
	}

	err = db.AutoMigrate(&models.Account{})
	if err != nil {
		log.Println("Error during migrations:", err)
		return nil, err
	}

	return &postgresRepository{db: db}, nil
}

func (r *postgresRepository) Close() {
	sqlDB, err := r.db.DB()
	if err == nil {
		err = sqlDB.Close()
		if err != nil {
			log.Println("Error closing postgres repository")
			log.Println(err)
		}
	}
}

func (r *postgresRepository) Ping(ctx context.Context) error {
	sqlDB, err := r.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Ping()
}

func (r *postgresRepository) PutAccount(ctx context.Context, a models.Account) (*models.Account, error) {
	if err := r.db.WithContext(ctx).Create(&a).Error; err != nil {
		return nil, err
	}

	return &a, nil
}

func (r *postgresRepository) GetAccountByEmail(ctx context.Context, email string) (*models.Account, error) {
	var a models.Account
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&a).Error; err != nil {
		return nil, err
	}

	return &a, nil
}

func (r *postgresRepository) GetAccountByID(ctx context.Context, id uuid.UUID) (*models.Account, error) {
	var a models.Account
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&a).Error; err != nil {
		return nil, err
	}

	return &a, nil
}

func (r *postgresRepository) ListAccount(ctx context.Context, skip, take int64) ([]*models.Account, error) {
	var accounts []*models.Account

	if err := r.db.WithContext(ctx).Offset(int(skip)).Limit(int(take)).Find(&accounts).Error; err != nil {
		return nil, err
	}

	return accounts, nil
}
