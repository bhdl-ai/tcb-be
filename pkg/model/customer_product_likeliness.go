package model

type CustomerProductLikeliness struct {
	Customer   string
	Product    string
	Likeliness float64
	Metadata   map[string]any
}

func (CustomerProductLikeliness) TableName() string {
	return "customer_product_likeliness"
}
