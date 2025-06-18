package model

type LikelihoodWeight struct {
	Field  string `gorm:"primaryKey"`
	Weight float64
}

func (LikelihoodWeight) TableName() string {
	return "likelihood_weights"
}
