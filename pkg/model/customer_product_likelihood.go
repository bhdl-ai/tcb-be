package model

import (
	"time"

	"tcb-be/pkg/common/gtype"
)

type CustomerProductLikelihood struct {
	CreatedAt         time.Time
	UserID            string
	CategoryID        string
	ProductID         string
	Likelihood        float64
	ModelID           string
	Metadata          gtype.JSON[map[string]any]
	Product           *Product `gorm:"foreignKey:ProductID;references:ProductID"`
	BoostedLikelihood float64  `gorm:"->"`
}

func (CustomerProductLikelihood) TableName() string {
	return "customer_product_likelihood"
}
