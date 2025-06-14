package model

import "tcb-be/pkg/common/gtype"

type Product struct {
	ProductID         string               `gorm:"type:TEXT;primaryKey"`
	Name              string               `gorm:"type:TEXT"`
	Category          string               `gorm:"type:TEXT"`
	Tier              string               `gorm:"type:TEXT"`
	Apr               float64              `gorm:"type:FLOAT"`
	RewardType        string               `gorm:"type:TEXT"`
	RewardValue       float64              `gorm:"type:FLOAT"`
	Eligibility       string               `gorm:"type:TEXT"`
	TenorMonths       float64              `gorm:"type:FLOAT"`
	RiskAdjMargin     float64              `gorm:"type:FLOAT"`
	HistConvRate      float64              `gorm:"type:FLOAT"`
	HistProfit        float64              `gorm:"type:FLOAT"`
	BudgetRemaining   float64              `gorm:"type:FLOAT"`
	MaxRedemptions    float64              `gorm:"type:FLOAT"`
	OfferDates        string               `gorm:"type:TEXT"`
	LaunchRecencyDays float64              `gorm:"type:FLOAT"`
	ComplianceTag     string               `gorm:"type:TEXT"`
	Channels          gtype.JSON[[]string] `gorm:"type:TEXT"`
	TargetSegments    gtype.JSON[[]string] `gorm:"type:TEXT"`
	GeoApplic         string               `gorm:"type:TEXT"`
	MerchantIndustry  string               `gorm:"type:TEXT"`
	CostToBank        float64              `gorm:"type:FLOAT"`
	ExpectedUtility   float64              `gorm:"type:FLOAT"`
	CrossSellScore    float64              `gorm:"type:FLOAT"`
	BundleDepth       float64              `gorm:"type:FLOAT"`
	ValidWindow       string               `gorm:"type:TEXT"`
	PopularityTrend   string               `gorm:"type:TEXT"`
}

func (Product) TableName() string {
	return "products"
}
