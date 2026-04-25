package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Subscription struct {
	ID          uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primary_key" json:"id"`
	ServiceName string    `gorm:"size:255;not null" json:"service_name" binding:"required"`
	Price       int       `gorm:"not null;check:price > 0" json:"price" binding:"required,min=1"`
	UserID      uuid.UUID `gorm:"type:uuid;not null" json:"user_id" binding:"required,uuid"`
	StartDate   string    `gorm:"size:7;not null" json:"start_date" binding:"required,len=7"`
	EndDate     *string   `gorm:"size:7" json:"end_date,omitempty"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Subscription) TableName() string {
	return "subscriptions"
}
