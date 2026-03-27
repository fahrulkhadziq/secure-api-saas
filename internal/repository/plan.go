package repository

import (
	"secure-api-saas/internal/model"
	"gorm.io/gorm"
)

type PlanRepository interface {
	Create(p *model.Plan) error
	FindByID(id uint) (*model.Plan, error)
}

type planRepo struct {
	db *gorm.DB
}

func NewPlanRepository(db *gorm.DB) PlanRepository {
	return &planRepo{db: db}
}

func (r *planRepo) Create(p *model.Plan) error {
	return r.db.Create(p).Error
}

func (r *planRepo) FindByID(id uint) (*model.Plan, error) {
	var p model.Plan
	if err := r.db.First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}
