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
	"snapshot_date":         {LineChart, TimeSeriesPlot},
	"age":                   {Histogram, BoxPlot},
	"gender":                {BarChart, PieChart},
	"marital_status":        {BarChart, PieChart},
	"education_level":       {BarChart},
	"employment_status":     {BarChart},
	"occupation":            {BarChart},
	"income_band":           {BarChart},
	"num_dependents":        {Histogram},
	"region":                {BarChart, GeoMap},
	"urban_rural":           {BarChart, PieChart},
	"geo_latitude":          {HeatMap, GeoMap},
	"geo_longitude":         {HeatMap, GeoMap},
	"account_tenure_months": {Histogram, LineChart},
	"avg_monthly_balance":   {Histogram, BoxPlot},
	"monthly_income":        {Histogram, ScatterPlot},
	"monthly_spending":      {Histogram, ScatterPlot},

	// 2d
	"monthly_income|monthly_spending": {ScatterPlot},
}
