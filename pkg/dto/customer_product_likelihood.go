package dto

type CustomerProductLikelihood struct {
	CreatedAt         int64          `json:"created_at"`
	UserID            string         `json:"user_id"`
	CategoryID        string         `json:"category_id"`
	ProductID         string         `json:"product_id"`
	Likelihood        float64        `json:"likelihood"`
	BoostedLikelihood float64        `json:"boosted_likelihood,omitempty"`
	ModelID           string         `json:"model_id"`
	Metadata          map[string]any `json:"metadata"`
	Product           *Product       `json:"product,omitempty"`
}
