package model

type Merchant struct {
	Model
	Code string
}

func (Merchant) TableName() string {
	return "merchants"
}
