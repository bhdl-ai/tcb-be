package dto

import (
	"tcb-be/pkg/common/logic/query"
	"tcb-be/pkg/common/logic/query/pagination"
)

type Product struct {
	DTO
	Name              string  `json:"name"`
	ProductId         string  `json:"productId"`
	Category          string  `json:"category"`
	Tier              string  `json:"tier"`
	Apr               float64 `json:"apr"`
	RewardType        string  `json:"rewardType"`
	RewardValue       float64 `json:"rewardValue"`
	Eligibility       string  `json:"eligibility"`
	TenorMonths       float64 `json:"tenorMonths"`
	RiskAdjMargin     float64 `json:"riskAdjMargin"`
	HistConvRate      float64 `json:"histConvRate"`
	HistProfit        float64 `json:"histProfit"`
	BudgetRemaining   float64 `json:"budgetRemaining"`
	MaxRedemptions    float64 `json:"maxRedemptions"`
	OfferDates        string  `json:"offerDates"`
	LaunchRecencyDays float64 `json:"launchRecencyDays"`
	ComplianceTag     string  `json:"complianceTag"`
	Channels          string  `json:"channels"`
	TargetSegments    string  `json:"targetSegments"`
	GeoApplic         string  `json:"geoApplic"`
	MerchantIndustry  string  `json:"merchantIndustry"`
	CostToBank        float64 `json:"costToBank"`
	ExpectedUtility   float64 `json:"expectedUtility"`
	CrossSellScore    float64 `json:"crossSellScore"`
	BundleDepth       float64 `json:"bundleDepth"`
	ValidWindow       string  `json:"validWindow"`
	PopularityTrend   string  `json:"popularityTrend"`
}

type ListProduct struct {
	pagination.Page
	Category string `query:"category"`
}

func (l ListProduct) Query() query.Applier {
	return query.NonZero(l.Category, query.Equal("category", l.Category))
}
