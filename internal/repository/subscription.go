package repository

import (
	"context"
	"user-subscriptions-service/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SubscriptionRepository interface {
	Create(ctx context.Context, sub *models.Subscription) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Subscription, error)
	GetByUserID(ctx context.Context, userID string) ([]models.Subscription, error)
	Update(ctx context.Context, sub *models.Subscription) error
	Delete(ctx context.Context, id uuid.UUID) error
	SumByPeriod(ctx context.Context, userID, serviceName, startDate, endDate string) (int, error)
}

type subscriptionRepository struct {
	db *gorm.DB
}

func NewSubscriptionRepository(db *gorm.DB) SubscriptionRepository {
	return &subscriptionRepository{db: db}
}

func (sr *subscriptionRepository) Create(ctx context.Context, sub *models.Subscription) error {
	return sr.db.WithContext(ctx).Create(sub).Error
}

func (sr *subscriptionRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Subscription, error) {
	var sub models.Subscription
	err := sr.db.WithContext(ctx).First(&sub, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

func (sr *subscriptionRepository) GetByUserID(ctx context.Context, userID string) ([]models.Subscription, error) {
	var subs []models.Subscription
	err := sr.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("start_date DESC").
		Find(&subs).Error
	return subs, err
}

func (sr *subscriptionRepository) Update(ctx context.Context, sub *models.Subscription) error {
	var existing models.Subscription
	err := sr.db.WithContext(ctx).First(&existing, "id = ?", sub.ID).Error
	if err != nil {
		return err
	}

	return sr.db.WithContext(ctx).
		Model(&existing).
		Updates(map[string]any{
			"service_name": sub.ServiceName,
			"price":        sub.Price,
			"user_id":      sub.UserID,
			"start_date":   sub.StartDate,
			"end_date":     sub.EndDate,
		}).Error
}

func (sr *subscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	var existing models.Subscription
	err := sr.db.WithContext(ctx).First(&existing, "id = ?", id).Error
	if err != nil {
		return err
	}

	return sr.db.WithContext(ctx).Delete(&existing).Error
}

func (sr *subscriptionRepository) SumByPeriod(ctx context.Context, userID, serviceName, startDate, endDate string) (int, error) {
	var total int64

	query := sr.db.WithContext(ctx).
		Model(&models.Subscription{}).
		Where("user_id = ?", userID).
		Where("start_date >= ?", startDate).
		Select("COALESCE(SUM(price), 0)")

	if serviceName != "" {
		query = query.Where("service_name = ?", serviceName)
	}

	if endDate != "" {
		query = query.Where("start_date <= ?", endDate)
	}

	err := query.Scan(&total).Error
	return int(total), err
}
