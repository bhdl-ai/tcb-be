package enum

type ChartType string

const (
	LineChart       ChartType = "line-chart"
	TimeSeriesPlot  ChartType = "time-series-plot"
	Histogram       ChartType = "histogram"
	BoxPlot         ChartType = "box-plot"
	BarChart        ChartType = "bar-chart"
	PieChart        ChartType = "pie-chart"
	GeoMap          ChartType = "geo-map"
	HeatMap         ChartType = "heat-map"
	ScatterPlot     ChartType = "scatter-plot"
	StackedBarChart ChartType = "stacked-bar-chart"
	RFMScatterPlot  ChartType = "rfm-scatter-plot"
	TreeMap         ChartType = "tree-map"
	NoneChart       ChartType = "none"
)

var FeatureChartMp = map[string][]ChartType{
	// 1d
	"snapshot_date":               {LineChart, TimeSeriesPlot},
	"age":                         {Histogram, BoxPlot},
	"gender":                      {BarChart, PieChart},
	"marital_status":              {BarChart, PieChart},
	"education_level":             {BarChart},
	"employment_status":           {BarChart},
	"occupation":                  {BarChart},
	"income_band":                 {BarChart},
	"num_dependents":              {Histogram},
	"region":                      {BarChart, GeoMap},
	"urban_rural":                 {BarChart, PieChart},
	"geo_latitude":                {HeatMap, GeoMap},
	"geo_longitude":               {HeatMap, GeoMap},
	"account_tenure_months":       {Histogram, LineChart},
	"avg_monthly_balance":         {Histogram, BoxPlot},
	"monthly_income":              {Histogram, ScatterPlot},
	"monthly_spending":            {Histogram, ScatterPlot},
	"loan_repayment_ratio":        {Histogram, BoxPlot},
	"overdraft_count_3m":          {BarChart, Histogram},
	"missed_loan_payments":        {Histogram, BarChart},
	"loan_to_deposit_ratio":       {Histogram, BoxPlot},
	"investment_activity_score":   {Histogram, BoxPlot},
	"has_savings_account":         {PieChart, BarChart},
	"has_credit_card":             {PieChart, BarChart},
	"has_mortgage":                {PieChart, StackedBarChart},
	"has_auto_loan":               {PieChart, StackedBarChart},
	"product_count":               {Histogram, LineChart},
	"product_breadth":             {Histogram, LineChart},
	"online_logins_30d":           {Histogram, LineChart},
	"mobile_app_logins_30d":       {Histogram, LineChart},
	"digital_txn_ratio":           {Histogram, LineChart, BoxPlot},
	"digital_engagement_score":    {Histogram, LineChart, BoxPlot},
	"credit_score":                {Histogram, BoxPlot},
	"external_credit_score":       {Histogram, BoxPlot},
	"risk_band":                   {BarChart},
	"kyc_status":                  {BarChart},
	"aml_flag":                    {PieChart, Histogram},
	"fraud_risk_score":            {PieChart, Histogram},
	"recency_days":                {Histogram, RFMScatterPlot},
	"frequency_90d":               {Histogram, RFMScatterPlot},
	"monetary_value_90d":          {Histogram, RFMScatterPlot},
	"churn_risk_score":            {Histogram, LineChart, BoxPlot},
	"customer_lifetime_value":     {Histogram, BoxPlot},
	"recent_salary_increase_flag": {PieChart},
	"received_inheritance_flag":   {PieChart},
	"contacted_by_agent":          {BarChart},
	"brand_loyalty_score":         {Histogram, BoxPlot},
	"next_product_needed":         {BarChart, TreeMap},
	"carbon_footprint_score":      {Histogram, LineChart},
	"social_media_activity_score": {Histogram, LineChart, ScatterPlot},
	"utility_payment_consistency": {Histogram, BoxPlot},

	// 2d
	"monthly_income|monthly_spending":           {ScatterPlot},
	"loan_to_deposit_ratio|credit_score":        {ScatterPlot},
	"product_count|customer_lifetime_value":     {ScatterPlot},
	"churn_risk_score|digital_engagement_score": {ScatterPlot},
	"snapshot_date|avg_monthly_balance":         {LineChart},
	"snapshot_date|digital_txn_ratio":           {LineChart},
	"gender|monthly_income":                     {BoxPlot, BarChart},
	"region|product_count":                      {BarChart},
	"risk_band|credit_score":                    {BoxPlot},
	"education_level|churn_risk_score":          {BoxPlot},
}
