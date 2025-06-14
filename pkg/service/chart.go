package service

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/samber/do/v2"

	"tcb-be/pkg/common/api"
	"tcb-be/pkg/common/logic/query"
	"tcb-be/pkg/common/memcache"
	"tcb-be/pkg/common/utility"
	"tcb-be/pkg/common/utility/tlf"
	"tcb-be/pkg/dto"
	"tcb-be/pkg/enum"
	"tcb-be/pkg/mapper"
	"tcb-be/pkg/repository"
)

type ChartService interface {
	GetChart(ctx context.Context, req dto.GetCharts) (api.IResponse, error)
}

type chartService struct {
	wg           sync.WaitGroup
	customerRepo repository.CustomerRepository
	productRepo  repository.ProductRepository
	cache        memcache.Cache[[]map[string]any]
	mpFeature    map[string]string
}

func NewChartService(di do.Injector) (ChartService, error) {
	s := &chartService{
		customerRepo: do.MustInvoke[repository.CustomerRepository](di),
		productRepo:  do.MustInvoke[repository.ProductRepository](di),
		cache:        memcache.New[[]map[string]any](time.Hour),
		mpFeature:    make(map[string]string),
	}
	go func() {
		t := time.NewTicker(time.Hour)
		defer t.Stop()
		if err := s.prepareData(context.Background()); err != nil {
			slog.ErrorContext(context.Background(), "failed to prepare chart data", "error", err)
		}
		for {
			select {
			case <-t.C:
				if err := s.prepareData(context.Background()); err != nil {
					slog.ErrorContext(context.Background(), "failed to prepare chart data", "error", err)
				}
			}
		}
	}()
	return s, nil
}

func (s *chartService) prepareData(ctx context.Context) error {
	s.wg.Add(1)
	defer s.wg.Done()
	customers, err := s.customerRepo.FindAll(ctx, query.Simple())
	if err != nil {
		return err
	}
	customerMaps := tlf.Map(tlf.Map(customers, mapper.Customer.ToDTO), utility.StructToMap)
	if len(customerMaps) != 0 {
		for k, _ := range customerMaps[0] {
			s.mpFeature[k] = "customer"
		}
	}
	s.cache.Set("customer", customerMaps)
	products, err := s.productRepo.FindAll(ctx, query.Simple())
	if err != nil {
		return err
	}
	productMaps := tlf.Map(tlf.Map(products, mapper.ProductToDTO), utility.StructToMap)
	if len(productMaps) != 0 {
		for k, _ := range productMaps[0] {
			s.mpFeature[k] = "product"
		}
	}
	s.cache.Set("product", productMaps)
	return nil
}

func (s *chartService) GetChart(ctx context.Context, req dto.GetCharts) (api.IResponse, error) {
	s.wg.Wait()
	customers, _ := s.cache.Get("customer")
	products, _ := s.cache.Get("product")
	data := map[string][]map[string]any{
		"customer": customers,
		"product":  products,
	}
	resps := make([]dto.ChartData, 0, len(req.Charts))
	for _, reqData := range req.Charts {
		key := s.mpFeature[reqData.Feature[0]]
		featureKey := strings.Join(reqData.Feature, "|")
		chartType := enum.FeatureChartMp[featureKey]

		chartData := make([][]any, 0, len(reqData.Feature))
		for _, feature := range reqData.Feature {
			featureData := tlf.Map(data[key], func(m map[string]any) any {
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
