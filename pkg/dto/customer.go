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
	UserID                  string  `query:"user_id"`
	AgeFrom                 int     `query:"age_from"`
	AgeTo                   int     `query:"age_to"`
	Occupation              string  `query:"occupation"`
	IncomeTier              string  `query:"income_tier"`
	MaritalStatus           string  `query:"marital_status"`
	HouseholdSize           string  `query:"household_size"`
	PreferredLanguage       string  `query:"preferred_language"`
	TenureYearsFrom         int     `query:"tenure_years_from"`
	TenureYearsTo           int     `query:"tenure_years_to"`
	AvgBalanceFrom          float64 `query:"avg_balance_from"`
	AvgBalanceTo            float64 `query:"avg_balance_to"`
	MortgageOutstandingFrom float64 `query:"mortgage_outstanding_from"`
	MortgageOutstandingTo   float64 `query:"mortgage_outstanding_to"`
	InvestmentsAumFrom      float64 `query:"investments_aum_from"`
	InvestmentsAumTo        float64 `query:"investments_aum_to"`
	MonthlySalaryFrom       float64 `query:"monthly_salary_from"`
	MonthlySalaryTo         float64 `query:"monthly_salary_to"`
	TopMcc                  string  `query:"top_mcc"`
	EcomPosRatioFrom        float64 `query:"ecom_pos_ratio_from"`
	EcomPosRatioTo          float64 `query:"ecom_pos_ratio_to"`
	OverseasShareFrom       float64 `query:"overseas_share_from"`
	OverseasShareTo         float64 `query:"overseas_share_to"`
	AvgBillPayAmtFrom       float64 `query:"avg_bill_pay_amt_from"`
	AvgBillPayAmtTo         float64 `query:"avg_bill_pay_amt_to"`
	CashWdFreqFrom          int     `query:"cash_wd_freq_from"`
	CashWdFreqTo            int     `query:"cash_wd_freq_to"`
	MobileLoginFreqFrom     int     `query:"mobile_login_freq_from"`
	MobileLoginFreqTo       int     `query:"mobile_login_freq_to"`
	DaysSincePushFrom       int     `query:"days_since_push_from"`
	DaysSincePushTo         int     `query:"days_since_push_to"`
	PreferredChannel        string  `query:"preferred_channel"`
	OfferCtrFrom            float64 `query:"offer_ctr_from"`
	OfferCtrTo              float64 `query:"offer_ctr_to"`
	OfferAcceptsFrom        int     `query:"offer_accepts_from"`
	OfferAcceptsTo          int     `query:"offer_accepts_to"`
	OfferFatigueFrom        float64 `query:"offer_fatigue_from"`
	OfferFatigueTo          float64 `query:"offer_fatigue_to"`
	DeclinedOfferCat        string  `query:"declined_offer_cat"`
	DayTime                 string  `query:"day_time"`
	SeasonFlag              string  `query:"season_flag"`
	GeoRegion               string  `query:"geo_region"`
	Weather                 string  `query:"weather"`
	RtSpendingTrigger       bool    `query:"rt_spending_trigger"`
	ClvScoreFrom            float64 `query:"clv_score_from"`
	ClvScoreTo              float64 `query:"clv_score_to"`
	ChurnRiskFrom           float64 `query:"churn_risk_from"`
	ChurnRiskTo             float64 `query:"churn_risk_to"`
	PropensityScores        string  `query:"propensity_scores"`
	Likelihood              float64 `query:"likelihood"`
}

func (l ListCustomer) Query() query.Applier {
	return query.And(
		query.Cmp("customer_product_likelihood.likelihood", ">=", l.Likelihood),
		query.NonZero(l.UserID,
			query.Equal("user_id", l.UserID),
		),
		query.NonZero(l.AgeFrom,
			query.Cmp("age", ">", l.AgeFrom),
		),
		query.NonZero(l.AgeTo,
			query.Cmp("age", "<", l.AgeTo),
		),
		query.NonZero(l.Occupation,
			query.Like("occupation", l.Occupation),
		),
		query.NonZero(l.IncomeTier,
			query.Like("income_tier", l.IncomeTier),
		),
		query.NonZero(l.MaritalStatus,
			query.Like("marital_status", l.MaritalStatus),
		),
		query.NonZero(l.HouseholdSize,
			query.Like("household_size", l.HouseholdSize),
		),
		query.NonZero(l.PreferredLanguage,
			query.Like("preferred_language", l.PreferredLanguage),
		),
		query.NonZero(l.TenureYearsFrom,
			query.Cmp("tenure_years", ">", l.TenureYearsFrom),
		),
		query.NonZero(l.TenureYearsTo,
			query.Cmp("tenure_years", "<", l.TenureYearsTo),
		),
		query.NonZero(l.AvgBalanceFrom,
			query.Cmp("avg_balance", ">", l.AvgBalanceFrom),
		),
		query.NonZero(l.AvgBalanceTo,
			query.Cmp("avg_balance", "<", l.AvgBalanceTo),
		),
		query.NonZero(l.MortgageOutstandingFrom,
			query.Cmp("mortgage_outstanding", ">", l.MortgageOutstandingFrom),
		),
		query.NonZero(l.MortgageOutstandingTo,
			query.Cmp("mortgage_outstanding", "<", l.MortgageOutstandingTo),
		),
		query.NonZero(l.InvestmentsAumFrom,
			query.Cmp("investments_aum", ">", l.InvestmentsAumFrom),
		),
		query.NonZero(l.InvestmentsAumTo,
			query.Cmp("investments_aum", "<", l.InvestmentsAumTo),
		),
		query.NonZero(l.MonthlySalaryFrom,
			query.Cmp("monthly_salary", ">", l.MonthlySalaryFrom),
		),
		query.NonZero(l.MonthlySalaryTo,
			query.Cmp("monthly_salary", "<", l.MonthlySalaryTo),
		),
		query.NonZero(l.TopMcc,
			query.Like("top_mcc", l.TopMcc),
		),
		query.NonZero(l.EcomPosRatioFrom,
			query.Cmp("ecom_pos_ratio", ">", l.EcomPosRatioFrom),
		),
		query.NonZero(l.EcomPosRatioTo,
			query.Cmp("ecom_pos_ratio", "<", l.EcomPosRatioTo),
		),
		query.NonZero(l.OverseasShareFrom,
			query.Cmp("overseas_share", ">", l.OverseasShareFrom),
		),
		query.NonZero(l.OverseasShareTo,
			query.Cmp("overseas_share", "<", l.OverseasShareTo),
		),
		query.NonZero(l.AvgBillPayAmtFrom,
			query.Cmp("avg_bill_pay_amt", ">", l.AvgBillPayAmtFrom),
		),
		query.NonZero(l.AvgBillPayAmtTo,
			query.Cmp("avg_bill_pay_amt", "<", l.AvgBillPayAmtTo),
		),
		query.NonZero(l.CashWdFreqFrom,
			query.Cmp("cash_wd_freq", ">", l.CashWdFreqFrom),
		),
		query.NonZero(l.CashWdFreqTo,
			query.Cmp("cash_wd_freq", "<", l.CashWdFreqTo),
		),
		query.NonZero(l.MobileLoginFreqFrom,
			query.Cmp("mobile_login_freq", ">", l.MobileLoginFreqFrom),
		),
		query.NonZero(l.MobileLoginFreqTo,
			query.Cmp("mobile_login_freq", "<", l.MobileLoginFreqTo),
		),
		query.NonZero(l.DaysSincePushFrom,
			query.Cmp("days_since_push", ">", l.DaysSincePushFrom),
		),
		query.NonZero(l.DaysSincePushTo,
			query.Cmp("days_since_push", "<", l.DaysSincePushTo),
		),
		query.NonZero(l.PreferredChannel,
			query.Like("preferred_channel", l.PreferredChannel),
		),
		query.NonZero(l.OfferCtrFrom,
			query.Cmp("offer_ctr", ">", l.OfferCtrFrom),
		),
		query.NonZero(l.OfferCtrTo,
			query.Cmp("offer_ctr", "<", l.OfferCtrTo),
		),
		query.NonZero(l.OfferAcceptsFrom,
			query.Cmp("offer_accepts", ">", l.OfferAcceptsFrom),
		),
		query.NonZero(l.OfferAcceptsTo,
			query.Cmp("offer_accepts", "<", l.OfferAcceptsTo),
		),
		query.NonZero(l.OfferFatigueFrom,
			query.Cmp("offer_fatigue", ">", l.OfferFatigueFrom),
		),
		query.NonZero(l.OfferFatigueTo,
			query.Cmp("offer_fatigue", "<", l.OfferFatigueTo),
		),
		query.NonZero(l.DeclinedOfferCat,
			query.Like("declined_offer_cat", l.DeclinedOfferCat),
		),
		query.NonZero(l.DayTime,
			query.Like("day_time", l.DayTime),
		),
		query.NonZero(l.SeasonFlag,
			query.Like("season_flag", l.SeasonFlag),
		),
		query.NonZero(l.GeoRegion,
			query.Like("geo_region", l.GeoRegion),
		),
		query.NonZero(l.Weather,
			query.Like("weather", l.Weather),
		),
		query.NonZero(l.RtSpendingTrigger,
			query.Equal("rt_spending_trigger", l.RtSpendingTrigger),
		),
		query.NonZero(l.ClvScoreFrom,
			query.Cmp("clv_score", ">", l.ClvScoreFrom),
		),
		query.NonZero(l.ClvScoreTo,
			query.Cmp("clv_score", "<", l.ClvScoreTo),
		),
		query.NonZero(l.ChurnRiskFrom,
			query.Cmp("churn_risk", ">", l.ChurnRiskFrom),
		),
		query.NonZero(l.ChurnRiskTo,
			query.Cmp("churn_risk", "<", l.ChurnRiskTo),
		),
		query.NonZero(l.PropensityScores,
			query.Like("propensity_scores", l.PropensityScores),
		),
	)
}
