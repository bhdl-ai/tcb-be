package dto

import (
	"tcb-be/pkg/common/logic/query"
	"tcb-be/pkg/common/logic/query/pagination"
)

type Product struct {
	Name              string   `json:"name"`
	ProductId         string   `json:"product_id"`
	Category          string   `json:"category"`
	Tier              string   `json:"tier"`
	Apr               float64  `json:"apr"`
	RewardType        string   `json:"reward_type"`
	RewardValue       float64  `json:"reward_value"`
	Eligibility       string   `json:"eligibility"`
	TenorMonths       float64  `json:"tenor_months"`
	RiskAdjMargin     float64  `json:"risk_adj_margin"`
	HistConvRate      float64  `json:"hist_conv_rate"`
	HistProfit        float64  `json:"hist_profit"`
	BudgetRemaining   float64  `json:"budget_remaining"`
	MaxRedemptions    float64  `json:"max_redemptions"`
	OfferDates        string   `json:"offer_dates"`
	LaunchRecencyDays float64  `json:"launch_recency_days"`
	ComplianceTag     string   `json:"compliance_tag"`
	Channels          []string `json:"channels"`
	TargetSegments    []string `json:"target_segments"`
	GeoApplic         string   `json:"geo_applic"`
	MerchantIndustry  string   `json:"merchant_industry"`
	CostToBank        float64  `json:"cost_to_bank"`
	ExpectedUtility   float64  `json:"expected_utility"`
	CrossSellScore    float64  `json:"cross_sell_score"`
	BundleDepth       float64  `json:"bundle_depth"`
	ValidWindow       string   `json:"valid_window"`
	PopularityTrend   string   `json:"popularity_trend"`
}

type ListProduct struct {
	pagination.Page
	Category string `query:"category"`
	Name     string `query:"name"`
	Tier     string `query:"tier"`
}

func (l ListProduct) Query() query.Applier {
	return query.And(
		query.NonZero(l.Category, query.Like("name", l.Name)),
		query.NonZero(l.Category, query.Equal("category", l.Category)),
		query.NonZero(l.Tier, query.Equal("tier", l.Tier)),
	)
}

type RecommendProduct struct {
	pagination.Page
	UserID     string  `param:"user_id" validate:"required"`
	Likelihood float64 `query:"likelihood"`
}

func (r RecommendProduct) InnerQuery() query.Applier {
	return query.And(
		query.Equal("user_id", r.UserID),
		query.Cmp("likelihood", ">=", r.Likelihood),
	)
}

func (r RecommendProduct) OuterQuery() query.Applier {
	return query.And()
}
