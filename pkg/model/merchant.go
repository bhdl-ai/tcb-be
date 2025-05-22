package model

type Merchant struct {
	Model
	Code string `gorm:"type:VARCHAR(50);NOT NULL;UNIQUE" json:"code"`
}

func (Merchant) TableName() string {
	return "merchants"
}
