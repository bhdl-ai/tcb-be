package model

import "time"

type CategoryScoreBoost struct {
	CreatedAt     time.Time
	UpdatedAt     time.Time
	CategoryID    string `gorm:"primaryKey"`
	Revenue       float64
	CrossSell     float64
	Priority      float64
	HistoricalCVR float64
	Risk          float64
	Quota         float64
}

func (CategoryScoreBoost) TableName() string {
	return "category_score_boosts"
}

type CategoryScoreBoostNorm struct {
	MinRevenue       float64
	MaxRevenue       float64
	MinCrossSell     float64
	MaxCrossSell     float64
	MinPriority      float64
	MaxPriority      float64
	MinHistoricalCVR float64
	MaxHistoricalCVR float64
	MinRisk          float64
	MaxRisk          float64
	MinQuota         float64
	MaxQuota         float64
}
