package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Tenant struct {
	Id        string    `gorm:"primaryKey" json:"id"`
	Name      string    `json:"name"`
	Status    bool      `json:"status"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}

func (m *Tenant) BeforeCreate(_ *gorm.DB) error {
	if m.Id == "" {
		m.Id = uuid.NewString()
	}

	return nil
}
