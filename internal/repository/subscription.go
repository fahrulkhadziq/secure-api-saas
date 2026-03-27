package repository

import (
	"secure-api-saas/internal/model"
	"gorm.io/gorm"
)

type SubscriptionRepository interface {
	Create(s *model.Subscription) error
	FindActiveByTenant(tenantID uint) (*model.Subscription, error)
}

type subscriptionRepo struct {
	db *gorm.DB
}

func NewSubscriptionRepository(db *gorm.DB) SubscriptionRepository {
	return &subscriptionRepo{db: db}
}

func (r *subscriptionRepo) Create(s *model.Subscription) error {
	return r.db.Create(s).Error
}

func (r *subscriptionRepo) FindActiveByTenant(tenantID uint) (*model.Subscription, error) {
	var s model.Subscription
	if err := r.db.Where("tenant_id = ? AND status = ?", tenantID, "active").First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}
