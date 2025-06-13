package model

type Customer struct {
	UserID              string
	Age                 int
	Occupation          string
	IncomeTier          string
	MaritalStatus       string
	HouseholdSize       string
	PreferredLanguage   string
	Products            string
	TenureYears         int
	AvgBalance          float64
	CcLimitUtil         string
	MortgageOutstanding float64
	InvestmentsAum      float64
	MonthlySalary       float64
	TopMcc              string
	EcomPosRatio        float64
	OverseasShare       float64
	AvgBillPayAmt       float64
	CashWdFreq          int
	MobileLoginFreq     int
	DaysSincePush       int
	PreferredChannel    string
	OfferCtr            float64
	OfferAccepts        int
	OfferFatigue        float64
	DeclinedOfferCat    string
	DayTime             string
	SeasonFlag          string
	GeoRegion           string
	Weather             string
	RtSpendingTrigger   bool
	ClvScore            float64
	ChurnRisk           float64
	PropensityScores    string
	PriceSensitivity    string
	PeerClusterVec      string
	UsageJourney        string
}

func (Customer) TableName() string {
	return "customers"
}
