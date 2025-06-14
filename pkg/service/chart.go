package service

import (
	"context"
	"strings"
	"time"

	"github.com/samber/do/v2"

	"tcb-be/pkg/common/api"
	"tcb-be/pkg/common/logic/query"
	"tcb-be/pkg/common/memcache"
	"tcb-be/pkg/common/utility"
	"tcb-be/pkg/common/utility/tlf"
	"tcb-be/pkg/dto"
	"tcb-be/pkg/enum"
	"tcb-be/pkg/model"
	"tcb-be/pkg/repository"
)

type ChartService interface {
	List(ctx context.Context) (api.IResponse, error)
	GetChart(ctx context.Context, req dto.GetCharts) (api.IResponse, error)
}

type chartService struct {
	ufsRepo repository.UserFeatureSnapshotRepository
	cache   memcache.Cache[[]*model.UserFeatureSnapshot]
}

func NewChartService(di do.Injector) (ChartService, error) {
	return &chartService{
		ufsRepo: do.MustInvoke[repository.UserFeatureSnapshotRepository](di),
		cache:   memcache.New[[]*model.UserFeatureSnapshot](time.Hour),
	}, nil
}

func (s *chartService) List(ctx context.Context) (api.IResponse, error) {
	res, err := s.ufsRepo.FindAll(ctx, query.Simple())
	if err != nil {
		return nil, err
	}
	return api.Success(res), nil
}

func (s *chartService) prepareData(ctx context.Context) error {

	return nil
}

func (s *chartService) GetChart(ctx context.Context, req dto.GetCharts) (api.IResponse, error) {
	rawData, ok := s.cache.Get("chart_data")
	if !ok {
		res, err := s.ufsRepo.FindAll(ctx, query.Simple())
		if err != nil {
			return nil, err
		}
		s.cache.Set("chart_data", res)
		rawData = res
	}
	data := make([]map[string]any, 0, len(rawData))
	for _, ufs := range rawData {
		data = append(data, utility.StructToMap(ufs))
	}
	resps := make([]dto.ChartData, 0, len(req.Charts))
	for _, reqData := range req.Charts {

		featureKey := strings.Join(reqData.Feature, "|")
		chartType := enum.FeatureChartMp[featureKey]

		chartData := make([][]any, 0, len(reqData.Feature))
		for _, feature := range reqData.Feature {
			featureData := tlf.Map(data, func(m map[string]any) any {
				return m[feature]
			})
			chartData = append(chartData, featureData)
		}
		resp := dto.ChartData{
			Feature: reqData.Feature,
			Name:    reqData.Name,
			Data:    chartData,
			Type:    chartType,
		}
		resps = append(resps, resp)
	}
	return api.Success(resps).WithMessage("ok"), nil
}
