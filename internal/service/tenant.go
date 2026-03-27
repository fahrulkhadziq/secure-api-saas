package service

import (
	"context"
	"secure-api-saas/internal/model"
	"secure-api-saas/internal/repository"
	"time"
)

type TenantService struct {
	tenants       repository.TenantRepository
	plans         repository.PlanRepository
	subscriptions repository.SubscriptionRepository
}

func NewTenantService(t repository.TenantRepository, p repository.PlanRepository, s repository.SubscriptionRepository) *TenantService {
	return &TenantService{tenants: t, plans: p, subscriptions: s}
}

func (s *TenantService) CreateTenant(ctx context.Context, name string) (*model.Tenant, error) {
	t := &model.Tenant{Name: name}
	if err := s.tenants.Create(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *TenantService) CreatePlan(ctx context.Context, name, description string, priceCents int) (*model.Plan, error) {
	p := &model.Plan{Name: name, Description: description, PriceCents: priceCents}
	if err := s.plans.Create(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *TenantService) SubscribeTenant(ctx context.Context, tenantID, planID uint) (*model.Subscription, error) {
	sub := &model.Subscription{TenantID: tenantID, PlanID: planID, Status: "active", ValidUntil: time.Now().AddDate(0, 1, 0)}
	if err := s.subscriptions.Create(sub); err != nil {
		return nil, err
	}
	return sub, nil
}

func (s *TenantService) GetActiveSubscription(tenantID uint) (*model.Subscription, error) {
	return s.subscriptions.FindActiveByTenant(tenantID)
}

func (s *TenantService) GetTenantByID(tenantID uint) (*model.Tenant, error) {
	return s.tenants.FindByID(tenantID)
}

func (s *TenantService) GuardTenantAccess(user *model.User, tenantID uint) bool {
	return user != nil && user.TenantID == tenantID
}
