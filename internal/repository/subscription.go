package repository

import (
	"context"
	"user-subscriptions-service/internal/models"

	"gorm.io/gorm"
)

type SubscriptionRepository interface {
	Create(ctx context.Context, sub *models.Subscription) error
	GetByUserID(ctx context.Context, userID string) ([]models.Subscription, error)
	SumByPeriod(ctx context.Context, userID, startDate, endDate string) (int, error)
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

func (sr *subscriptionRepository) GetByUserID(ctx context.Context, userID string) ([]models.Subscription, error) {
	var subs []models.Subscription
	err := sr.db.WithContext(ctx).
		Where("user_id = ? AND deleted_at IS NULL", userID).
		Order("start_date DESC").
		Find(&subs).Error
	return subs, err
}

func (sr *subscriptionRepository) SumByPeriod(ctx context.Context, userID, startDate, endDate string) (int, error) {
	var total int64
	query := sr.db.WithContext(ctx).
		Model(&models.Subscription{}).
		Where("user_id = ? AND deleted_at IS NULL", userID).
		Where("start_date >= ?", startDate).
		Select("COALESCE(SUM(price), 0)")

	if endDate != "" {
		query = query.Where("start_date <= ?", endDate)
	}

	err := query.Scan(&total).Error
	return int(total), err
}
