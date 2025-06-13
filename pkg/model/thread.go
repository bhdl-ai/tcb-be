package model

import "gorm.io/gorm"

type Thread struct {
	gorm.Model
	ThreadID string `gorm:"varchar(255);NOT NULL;UNIQUE"`
	Name     string `gorm:"type:VARCHAR(255);NOT NULL"`
	Category string `gorm:"type:VARCHAR(255)"`
}

func (Thread) TableName() string {
	return "threads"
}
