package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Subscription struct {
	ID          uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`       // primaryKey (camelCase)
	ServiceName string    `gorm:"size:255;not null;index" json:"service_name" binding:"required"` // +index
	Price       int       `gorm:"not null;check:price > 0" json:"price" binding:"required,min=1"`
	UserID      uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id" binding:"required,uuid"`  // +index
	StartDate   string    `gorm:"size:7;not null;index" json:"start_date" binding:"required,len=7"` // +index
	EndDate     *string   `gorm:"size:7" json:"end_date,omitempty"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Subscription) TableName() string {
	return "subscriptions"
}
