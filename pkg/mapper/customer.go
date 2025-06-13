package mapper

import (
	"tcb-be/pkg/dto"
	"tcb-be/pkg/model"
)

type customerMapper struct{}

var Customer customerMapper

func (customerMapper) ToDTO(m *model.Customer) *dto.Customer {
	if m == nil {
		return nil
	}
	return &dto.Customer{
		UserID:              m.UserID,
		Age:                 m.Age,
		Occupation:          m.Occupation,
		IncomeTier:          m.IncomeTier,
		MaritalStatus:       m.MaritalStatus,
		HouseholdSize:       m.HouseholdSize,
		PreferredLanguage:   m.PreferredLanguage,
		Products:            m.Products,
		TenureYears:         m.TenureYears,
		AvgBalance:          m.AvgBalance,
		CcLimitUtil:         m.CcLimitUtil,
		MortgageOutstanding: m.MortgageOutstanding,
		InvestmentsAum:      m.InvestmentsAum,
		MonthlySalary:       m.MonthlySalary,
		TopMcc:              m.TopMcc,
		EcomPosRatio:        m.EcomPosRatio,
		OverseasShare:       m.OverseasShare,
		AvgBillPayAmt:       m.AvgBillPayAmt,
		CashWdFreq:          m.CashWdFreq,
		MobileLoginFreq:     m.MobileLoginFreq,
		DaysSincePush:       m.DaysSincePush,
		PreferredChannel:    m.PreferredChannel,
		OfferCtr:            m.OfferCtr,
		OfferAccepts:        m.OfferAccepts,
		OfferFatigue:        m.OfferFatigue,
		DeclinedOfferCat:    m.DeclinedOfferCat,
		DayTime:             m.DayTime,
		SeasonFlag:          m.SeasonFlag,
		GeoRegion:           m.GeoRegion,
		Weather:             m.Weather,
		RtSpendingTrigger:   m.RtSpendingTrigger,
		ClvScore:            m.ClvScore,
		ChurnRisk:           m.ChurnRisk,
		PropensityScores:    m.PropensityScores,
		PriceSensitivity:    m.PriceSensitivity,
		PeerClusterVec:      m.PeerClusterVec,
		UsageJourney:        m.UsageJourney,
	}
}
