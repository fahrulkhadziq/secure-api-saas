package model

import "time"

type Subscription struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	TenantID   uint      `gorm:"index" json:"tenant_id"`
	PlanID     uint      `gorm:"index" json:"plan_id"`
	Status     string    `gorm:"size:50" json:"status"`
	ValidUntil time.Time `json:"valid_until"`
}
