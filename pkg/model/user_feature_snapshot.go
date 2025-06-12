package model

import (
	"time"
)

type UserFeatureSnapshot struct {
	CustomerID                string    `json:"customer_id"`
	SnapshotDate              time.Time `json:"snapshot_date"`
	Age                       int       `json:"age"`
	Gender                    string    `json:"gender"`
	MaritalStatus             string    `json:"marital_status"`
	EducationLevel            string    `json:"education_level"`
	EmploymentStatus          string    `json:"employment_status"`
	Occupation                string    `json:"occupation"`
	IncomeBand                string    `json:"income_band"`
	NumDependents             int       `json:"num_dependents"`
	Region                    string    `json:"region"`
	UrbanRural                string    `json:"urban_rural"`
	GeoLatitude               float64   `json:"geo_latitude"`
	GeoLongitude              float64   `json:"geo_longitude"`
	AccountTenureMonths       int       `json:"account_tenure_months"`
	AvgMonthlyBalance         float64   `json:"avg_monthly_balance"`
	MonthlyIncome             float64   `json:"monthly_income"`
	MonthlySpending           float64   `json:"monthly_spending"`
	LoanRepaymentRatio        float64   `json:"loan_repayment_ratio"`
	OverdraftCount3M          int       `json:"overdraft_count_3_m"`
	MissedLoanPayments        int       `json:"missed_loan_payments"`
	LoanToDepositRatio        float64   `json:"loan_to_deposit_ratio"`
	InvestmentActivityScore   int       `json:"investment_activity_score"`
	HasSavingsAccount         bool      `json:"has_savings_account"`
	HasCreditCard             bool      `json:"has_credit_card"`
	HasMortgage               bool      `json:"has_mortgage"`
	HasAutoLoan               bool      `json:"has_auto_loan"`
	HasInvestmentAccount      bool      `json:"has_investment_account"`
	HasInsurancePolicy        bool      `json:"has_insurance_policy"`
	ProductCount              int       `json:"product_count"`
	ProductBreadth            int       `json:"product_breadth"`
	OnlineLogins30D           int       `json:"online_logins_30_d"`
	MobileAppLogins30D        int       `json:"mobile_app_logins_30_d"`
	DigitalTXNRatio           float64   `json:"digital_txn_ratio"`
	DigitalEngagementScore    int       `json:"digital_engagement_score"`
	CreditScore               int       `json:"credit_score"`
	RiskBand                  string    `json:"risk_band"`
	KYCStatus                 string    `json:"kyc_status"`
	AMLFlag                   bool      `json:"aml_flag"`
	FraudRiskScore            float64   `json:"fraud_risk_score"`
	RecencyDays               int       `json:"recency_days"`
	Frequency90D              int       `json:"frequency_90_d"`
	MonetaryValue90D          float64   `json:"monetary_value_90_d"`
	ChurnRiskScore            float64   `json:"churn_risk_score"`
	CustomerLifetimeValue     float64   `json:"customer_lifetime_value"`
	RecentSalaryIncreaseFlag  bool      `json:"recent_salary_increase_flag"`
	ReceivedInheritanceFlag   bool      `json:"received_inheritance_flag"`
	ContactedByAgent          bool      `json:"contacted_by_agent"`
	BrandLoyaltyScore         float64   `json:"brand_loyalty_score"`
	NextProductNeeded         string    `json:"next_product_needed"`
	CarbonFootprintScore      float64   `json:"carbon_footprint_score"`
	SocialMediaActivityScore  float64   `json:"social_media_activity_score"`
	ExternalCreditScore       int       `json:"external_credit_score"`
	UtilityPaymentConsistency float64   `json:"utility_payment_consistency"`
}

func (UserFeatureSnapshot) TableName() string {
	return "user_feature_snapshot"
}
