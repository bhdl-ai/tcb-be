package model

import (
	"gorm.io/gorm"
	"time"
)

type IModel interface {
	SetCreatedBy(createdBy string)
	SetUpdatedBy(updatedBy string)
}

type Model struct {
	ID        uint `gorm:"primarykey"`
	CreatedAt time.Time
	CreatedBy string `gorm:"type:VARCHAR(255)"`
	UpdatedAt time.Time
	UpdatedBy string         `gorm:"type:VARCHAR(255)"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (m *Model) SetCreatedBy(createdBy string) {
	m.CreatedBy = createdBy
}

func (m *Model) SetUpdatedBy(updatedBy string) {
	m.UpdatedBy = updatedBy
}
