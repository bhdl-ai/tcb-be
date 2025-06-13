package dto

import (
	"tcb-be/pkg/common/logic/query"
	"tcb-be/pkg/common/logic/query/pagination"
)

type Customer struct {
	UserID              string  `json:"user_id"`
	Age                 int     `json:"age"`
	Occupation          string  `json:"occupation"`
	IncomeTier          string  `json:"income_tier"`
	MaritalStatus       string  `json:"marital_status"`
	HouseholdSize       string  `json:"household_size"`
	PreferredLanguage   string  `json:"preferred_language"`
	Products            any     `json:"products"`
	TenureYears         int     `json:"tenure_years"`
	AvgBalance          float64 `json:"avg_balance"`
	CcLimitUtil         any     `json:"cc_limit_util"`
	MortgageOutstanding float64 `json:"mortgage_outstanding"`
	InvestmentsAum      float64 `json:"investments_aum"`
	MonthlySalary       float64 `json:"monthly_salary"`
	TopMcc              string  `json:"top_mcc"`
	EcomPosRatio        float64 `json:"ecom_pos_ratio"`
	OverseasShare       float64 `json:"overseas_share"`
	AvgBillPayAmt       float64 `json:"avg_bill_pay_amt"`
	CashWdFreq          int     `json:"cash_wd_freq"`
	MobileLoginFreq     int     `json:"mobile_login_freq"`
	DaysSincePush       int     `json:"days_since_push"`
	PreferredChannel    string  `json:"preferred_channel"`
	OfferCtr            float64 `json:"offer_ctr"`
	OfferAccepts        int     `json:"offer_accepts"`
	OfferFatigue        float64 `json:"offer_fatigue"`
	DeclinedOfferCat    string  `json:"declined_offer_cat"`
	DayTime             string  `json:"day_time"`
	SeasonFlag          string  `json:"season_flag"`
	GeoRegion           string  `json:"geo_region"`
	Weather             string  `json:"weather"`
	RtSpendingTrigger   bool    `json:"rt_spending_trigger"`
	ClvScore            float64 `json:"clv_score"`
	ChurnRisk           float64 `json:"churn_risk"`
	PropensityScores    string  `json:"propensity_scores"`
	PriceSensitivity    any     `json:"price_sensitivity"`
	PeerClusterVec      any     `json:"peer_cluster_vec"`
	UsageJourney        any     `json:"usage_journey"`
}

type ListCustomer struct {
	pagination.Page
	UserID string `query:"user_id"`
}

func (l ListCustomer) Query() query.Applier {
	return query.NonZero(l.UserID, query.Equal("user_id", l.UserID))
}
