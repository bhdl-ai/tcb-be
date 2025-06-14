package model

import (
	"time"

	"tcb-be/pkg/common/gtype"
)

type History struct {
	ID        uint            `gorm:"primaryKey;autoIncrement;type:BIGINT"`
	CreatedAt time.Time       `gorm:"type:TIMESTAMP;default:CURRENT_TIMESTAMP"`
	Sender    string          `gorm:"type:TEXT"`
	ThreadID  string          `gorm:"type:TEXT"`
	Type      string          `gorm:"type:TEXT"`
	Content   string          `gorm:"type:TEXT"`
	Data      gtype.JSON[any] `gorm:"type:JSON;default:'{}'"` // JSON field to store additional data
}

func (History) TableName() string {
	return "histories"
}
