package service

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"

	"tcb-be/pkg/adapter/ai"
	"tcb-be/pkg/common/api"
	"tcb-be/pkg/common/utility"
	"tcb-be/pkg/dto"
)

type AIService interface {
	FeatureSelect(c echo.Context, req ai.FeatureSelection) (api.IResponse, error)
	History(ctx context.Context, req ai.ListHistory) (api.IResponse, error)
	TrainModelAgent(c echo.Context, req ai.TrainModelAgent) (api.IResponse, error)
	FeedBack(ctx context.Context, req ai.FeedBack) (api.IResponse, error)
	Inference(ctx context.Context, req ai.Inference) (api.IResponse, error)
	Info(ctx context.Context) (api.IResponse, error)
}

type aiService struct {
	aiAdapter ai.Adapter
}

func NewAIService(di do.Injector) (AIService, error) {
	return &aiService{
		aiAdapter: do.MustInvoke[ai.Adapter](di),
	}, nil
}

func (a *aiService) History(ctx context.Context, req ai.ListHistory) (api.IResponse, error) {
	resp, err := a.aiAdapter.History(ctx, req)
	if err != nil {
		return nil, err
	}
	return api.Success(resp.Messages), nil
}

func sseWrite(w *echo.Response, sseChan chan ai.SSE, close chan struct{}) (api.IResponse, error) {
	w.Header().Set(echo.HeaderContentType, "text/event-stream")
	w.Header().Set(echo.HeaderCacheControl, "no-cache")
	w.Header().Set(echo.HeaderConnection, "keep-alive")
	for {
		select {
		case <-close:
			return api.Success("ok"), nil
		case sse := <-sseChan:

			data := dto.SSE{
				Event: sse.Type,
				Data:  sse.Content,
			}
			if sse.Type == "message" {
				messageData, err := utility.MapToStruct[ai.MessageContent](sse.Content)
				if err == nil {
					if messageData.Type == "tool" {
						var contentJson any
						if err := json.Unmarshal([]byte(messageData.Content.(string)), &contentJson); err == nil {
							messageData.Content = contentJson
						}
					}
					data.Data = messageData
				}

			}
			if err := data.Write(w); err != nil {
				return nil, err
			}
			w.Flush()
		}
	}
}

func (a *aiService) FeatureSelect(c echo.Context, req ai.FeatureSelection) (api.IResponse, error) {
	ctx := c.Request().Context()
	w := c.Response()

	sseChan, closeChan, err := a.aiAdapter.FeatureSelect(ctx, req)
	if err != nil {
		slog.ErrorContext(ctx, "error when call aiAdapter.FeatureSelect", "error", err)
		return nil, err
	}
	return sseWrite(w, sseChan, closeChan)
}

func (a *aiService) TrainModelAgent(c echo.Context, req ai.TrainModelAgent) (api.IResponse, error) {
	ctx := c.Request().Context()
	w := c.Response()

	sseChan, closeChan, err := a.aiAdapter.TrainModelAgent(ctx, req)
	if err != nil {
		slog.ErrorContext(ctx, "error when call aiAdapter.TrainModelAgent", "error", err)
		return nil, err
	}
	return sseWrite(w, sseChan, closeChan)
}

func (a *aiService) FeedBack(ctx context.Context, req ai.FeedBack) (api.IResponse, error) {
	resp, err := a.aiAdapter.FeedBack(ctx, req)
	if err != nil {
		slog.ErrorContext(ctx, "error when call aiAdapter.FeedBack", "error", err)
		return nil, err
	}
	return api.Success(resp), nil
}

func (a *aiService) Inference(ctx context.Context, req ai.Inference) (api.IResponse, error) {
	resp, err := a.aiAdapter.Inference(ctx, req)
	if err != nil {
		slog.ErrorContext(ctx, "error when call aiAdapter.Inference", "error", err)
		return nil, err
	}
	return api.Success(resp), nil
}

func (a *aiService) Info(ctx context.Context) (api.IResponse, error) {
	resp, err := a.aiAdapter.Info(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "error when call aiAdapter.Info", "error", err)
		return nil, err
	}
	return api.Success(resp), nil
}
