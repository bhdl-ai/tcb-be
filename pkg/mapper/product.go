package mapper

import (
	"tcb-be/pkg/dto"
	"tcb-be/pkg/model"
)

func ProductToDTO(m *model.Product) *dto.Product {
	if m == nil {
		return nil
	}
	return &dto.Product{
		DTO:               BaseToDTO(m.Model),
		Name:              m.Name,
		ProductId:         m.ProductId,
		Category:          m.Category,
		Tier:              m.Tier,
		Apr:               m.Apr,
		RewardType:        m.RewardType,
		RewardValue:       m.RewardValue,
		Eligibility:       m.Eligibility,
		TenorMonths:       m.TenorMonths,
		RiskAdjMargin:     m.RiskAdjMargin,
		HistConvRate:      m.HistConvRate,
		HistProfit:        m.HistProfit,
		BudgetRemaining:   m.BudgetRemaining,
		MaxRedemptions:    m.MaxRedemptions,
		OfferDates:        m.OfferDates,
		LaunchRecencyDays: m.LaunchRecencyDays,
		ComplianceTag:     m.ComplianceTag,
		Channels:          m.Channels,
		TargetSegments:    m.TargetSegments,
		GeoApplic:         m.GeoApplic,
		MerchantIndustry:  m.MerchantIndustry,
		CostToBank:        m.CostToBank,
		ExpectedUtility:   m.ExpectedUtility,
		CrossSellScore:    m.CrossSellScore,
		BundleDepth:       m.BundleDepth,
		ValidWindow:       m.ValidWindow,
		PopularityTrend:   m.PopularityTrend,
	}
}
