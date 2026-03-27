package repository

import (
	"secure-api-saas/internal/model"
	"gorm.io/gorm"
)

type TenantRepository interface {
	Create(t *model.Tenant) error
	FindByID(id uint) (*model.Tenant, error)
}

type tenantRepo struct {
	db *gorm.DB
}

func NewTenantRepository(db *gorm.DB) TenantRepository {
	return &tenantRepo{db: db}
}

func (r *tenantRepo) Create(t *model.Tenant) error {
	return r.db.Create(t).Error
}

func (r *tenantRepo) FindByID(id uint) (*model.Tenant, error) {
	var t model.Tenant
	if err := r.db.First(&t, id).Error; err != nil {
		return nil, err
	}
	return &t, nil
}
