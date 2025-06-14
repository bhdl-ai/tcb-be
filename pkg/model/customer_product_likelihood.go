package model

type CustomerProductLikelihood struct {
	Customer   string
	Product    string
	Likelihood float64
	Metadata   map[string]any
}

func (CustomerProductLikelihood) TableName() string {
	return "customer_product_likelihood"
}
