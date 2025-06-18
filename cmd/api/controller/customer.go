package controller

import (
	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"

	"tcb-be/pkg/common/api"
	"tcb-be/pkg/service"
)

type customerController struct {
	api.Controller
	customerService service.CustomerService
}

func NewCustomerController(di do.Injector) api.Controller {
	return &customerController{
		customerService: do.MustInvoke[service.CustomerService](di),
	}
}

func (c *customerController) Register(g *echo.Group) {
	g = g.Group("/customer")
	g.GET("", c.List)
	g.GET("/:user_id/recommend", c.Recommend)
}

// List godoc
//
//	@Summary		List Customers
//	@Description	List all customers
//	@ID				list-customers
//	@Tags			Customer
//	@Accept			json
//	@Produce		json
//	@Param			page						query		int								false	"Page number (default 1)"
//	@Param			pageSize					query		int								false	"Number of items per page (default 10)"
//	@Param			customer_id					query		string							false	"Customer ID to filter by"
//	@Param			age_from					query		int								false	"AgeFrom to filter by"
//	@Param			age_to						query		int								false	"AgeTo to filter by"
//	@Param			occupation					query		string							false	"Occupation to filter by"
//	@Param			income_tier					query		string							false	"IncomeTier to filter by"
//	@Param			marital_status				query		string							false	"MaritalStatus to filter by"
//	@Param			household_size				query		string							false	"HouseholdSize to filter by"
//	@Param			preferred_language			query		string							false	"PreferredLanguage to filter by"
//	@Param			tenure_years_from			query		int								false	"TenureYearsFrom to filter by"
//	@Param			tenure_years_to				query		int								false	"TenureYearsTo to filter by"
//	@Param			avg_balance_from			query		float64							false	"AvgBalanceFrom to filter by"
//	@Param			avg_balance_to				query		float64							false	"AvgBalanceTo to filter by"
//	@Param			mortgage_outstanding_from	query		float64							false	"MortgageOutstandingFrom to filter by"
//	@Param			mortgage_outstanding_to		query		float64							false	"MortgageOutstandingTo to filter by"
//	@Param			investments_aum_from		query		float64							false	"InvestmentsAumFrom to filter by"
//	@Param			investments_aum_to			query		float64							false	"InvestmentsAumTo to filter by"
//	@Param			monthly_salary_from			query		float64							false	"MonthlySalaryFrom to filter by"
//	@Param			monthly_salary_to			query		float64							false	"MonthlySalaryTo to filter by"
//	@Param			top_mcc						query		string							false	"TopMcc to filter by"
//	@Param			ecom_pos_ratio_from			query		float64							false	"EcomPosRatioFrom to filter by"
//	@Param			ecom_pos_ratio_to			query		float64							false	"EcomPosRatioTo to filter by"
//	@Param			overseas_share_from			query		float64							false	"OverseasShareFrom to filter by"
//	@Param			overseas_share_to			query		float64							false	"OverseasShareTo to filter by"
//	@Param			avg_bill_pay_amt_from		query		float64							false	"AvgBillPayAmtFrom to filter by"
//	@Param			avg_bill_pay_amt_to			query		float64							false	"AvgBillPayAmtTo to filter by"
//	@Param			cash_wd_freq_from			query		int								false	"CashWdFreqFrom to filter by"
//	@Param			cash_wd_freq_to				query		int								false	"CashWdFreqTo to filter by"
//	@Param			mobile_login_freq_from		query		int								false	"MobileLoginFreqFrom to filter by"
//	@Param			mobile_login_freq_to		query		int								false	"MobileLoginFreqTo to filter by"
//	@Param			days_since_push_from		query		int								false	"DaysSincePushFrom to filter by"
//	@Param			days_since_push_to			query		int								false	"DaysSincePushTo to filter by"
//	@Param			preferred_channel			query		string							false	"PreferredChannel to filter by"
//	@Param			offer_ctr_from				query		float64							false	"OfferCtrFrom to filter by"
//	@Param			offer_ctr_to				query		float64							false	"OfferCtrTo to filter by"
//	@Param			offer_accepts_from			query		int								false	"OfferAcceptsFrom to filter by"
//	@Param			offer_accepts_to			query		int								false	"OfferAcceptsTo to filter by"
//	@Param			offer_fatigue_from			query		float64							false	"OfferFatigueFrom to filter by"
//	@Param			offer_fatigue_to			query		float64							false	"OfferFatigueTo to filter by"
//	@Param			declined_offer_cat			query		string							false	"DeclinedOfferCat to filter by"
//	@Param			day_time					query		string							false	"DayTime to filter by"
//	@Param			season_flag					query		string							false	"SeasonFlag to filter by"
//	@Param			geo_region					query		string							false	"GeoRegion to filter by"
//	@Param			weather						query		string							false	"Weather to filter by"
//	@Param			rt_spending_trigger			query		bool							false	"RtSpendingTrigger to filter by"
//	@Param			clv_score_from				query		float64							false	"ClvScoreFrom to filter by"
//	@Param			clv_score_to				query		float64							false	"ClvScoreTo to filter by"
//	@Param			churn_risk_from				query		float64							false	"ChurnRiskFrom to filter by"
//	@Param			churn_risk_to				query		float64							false	"ChurnRiskTo to filter by"
//	@Param			propensity_scores			query		string							false	"PropensityScores to filter by"
//	@Param			likelihood					query		float64							false	"Likelihood threshold for filtering"
//	@Success		200							{object}	api.Response[[]dto.Customer]	"Success Response"
//	@Failure		400							{object}	api.Response[string]			"Bad Request"
//	@Failure		500							{object}	api.Response[string]			"Internal Server Error"
//	@Router			/customer [get]
func (c *customerController) List(e echo.Context) error {
	return api.Execute(e, c.customerService.List)
}

// Recommend godoc
//
//	@Summary		Recommend Products
//	@Description	Recommend products for a customer based on their profile
//	@ID				recommend-products
//	@Tags			Customer
//	@Accept			json
//	@Produce		json
//	@Param			page		query		int												false	"Page number (default 1)"
//	@Param			pageSize	query		int												false	"Number of items per page (default 10)"
//	@Param			user_id		path		string											false	"Customer ID to filter by"
//	@Param			likelihood	query		float64											false	"Likelihood threshold for recommendations"
//	@Success		200			{object}	api.Response[[]dto.CustomerProductLikelihood]	"Success Response"
//	@Failure		400			{object}	api.Response[string]							"Bad Request"
//	@Failure		500			{object}	api.Response[string]							"Internal Server Error"
//	@Router			/customer/{user_id}/recommend [get]
func (c *customerController) Recommend(e echo.Context) error {
	return api.Execute(e, c.customerService.Recommend)
}
