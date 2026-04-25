package handlers

import (
	"user-subscriptions-service/internal/models"

	"github.com/google/uuid"
)

type CreateSubscriptionRequest struct {
	ServiceName string  `json:"service_name" binding:"required"`
	Price       int     `json:"price" binding:"required,min=1"`
	UserID      string  `json:"user_id" binding:"required,uuid"`
	StartDate   string  `json:"start_date" binding:"required,len=7"`
	EndDate     *string `json:"end_date,omitempty"`
}

type SubscriptionIDParams struct {
	ID string `uri:"id" binding:"required,uuid"`
}

type UpdateSubscriptionRequest struct {
	ServiceName string  `json:"service_name" binding:"required"`
	Price       int     `json:"price" binding:"required,min=1"`
	UserID      string  `json:"user_id" binding:"required,uuid"`
	StartDate   string  `json:"start_date" binding:"required,len=7"`
	EndDate     *string `json:"end_date,omitempty"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type SumResponse struct {
	Total int `json:"total"`
}

func (r CreateSubscriptionRequest) toModel() *models.Subscription {
	id := uuid.New()
	sub := &models.Subscription{
		ID:          id,
		ServiceName: r.ServiceName,
		Price:       r.Price,
		UserID:      uuid.MustParse(r.UserID),
		StartDate:   r.StartDate,
		EndDate:     r.EndDate,
	}
	return sub
}
