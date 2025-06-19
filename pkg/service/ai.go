package service

import (
	"context"
	"encoding/json"
	"log/slog"
	"math/rand/v2"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"

	"tcb-be/pkg/adapter/ai"
	"tcb-be/pkg/common/api"
	"tcb-be/pkg/common/errors"
	"tcb-be/pkg/common/gtype"
	"tcb-be/pkg/common/utility"
	"tcb-be/pkg/dto"
	"tcb-be/pkg/model"
	"tcb-be/pkg/repository"
)

type AIService interface {
	FeatureSelect(c echo.Context, req dto.FeatureSelect) (api.IResponse, error)
	TrainModelAgent(c echo.Context, req dto.TrainModelAgent) (api.IResponse, error)
	Explain(c echo.Context, req dto.ExplainModel) (api.IResponse, error)
	FeedBack(ctx context.Context, req ai.FeedBack) (api.IResponse, error)
	Inference(ctx context.Context, req ai.Inference) (api.IResponse, error)
	Info(ctx context.Context) (api.IResponse, error)
	ETL(c echo.Context, req dto.ETL) (api.IResponse, error)
	SchemaAnalyze(c echo.Context, req dto.ETL) (api.IResponse, error)
	CodeClean(c echo.Context, req dto.CodeClean) (api.IResponse, error)
}

type aiService struct {
	aiAdapter            ai.Adapter
	historyRepo          repository.HistoryRepository
	schemaExtractService SchemaExtractService
}

func NewAIService(di do.Injector) (AIService, error) {
	seService, err := NewSchemaExtractService(di)
	if err != nil {
		return nil, err
	}
	return &aiService{
		aiAdapter:            do.MustInvoke[ai.Adapter](di),
		historyRepo:          do.MustInvoke[repository.HistoryRepository](di),
		schemaExtractService: seService,
	}, nil
}

func sseWrite(w *echo.Response, sseChan chan ai.SSE, close chan struct{}, handler func(data dto.SSE) error) (api.IResponse, error) {
	w.Header().Set(echo.HeaderContentType, "text/event-stream")
	w.Header().Set(echo.HeaderCacheControl, "no-cache")
	w.Header().Set(echo.HeaderConnection, "keep-alive")
	for {
		select {
		case <-close:
			return api.Success("ok"), nil
		case sse := <-sseChan:
			time.Sleep(3 + time.Millisecond*time.Duration(rand.IntN(3)))
			data := dto.SSE{
				Event: sse.Type,
				Data:  sse.Content,
			}
			if sse.Type == "message" {
				messageData, err := utility.MapToStruct[ai.MessageContent](sse.Content)
				if err == nil {
					if messageData.Type == "tool" {
						var contentJson map[string]any
						if err := json.Unmarshal([]byte(messageData.Content.(string)), &contentJson); err == nil {
							messageData.Content = contentJson
						}
					}
					data.Data = messageData
				}

			}
			if handler != nil {
				if err := handler(data); err != nil {
					slog.Error("error when handle SSE data", "error", err, "data", data)
					return nil, err
				}
			}
			if err := data.Write(w); err != nil {
				slog.Error("error when write SSE data", "error", err, "data", data)
				return nil, err
			}
			w.Flush()
		}
	}
}

func (a *aiService) historyHandler(ctx context.Context, threadID string) func(data dto.SSE) error {
	return func(data dto.SSE) error {

		if data.Event != "message" {
			return nil
		}
		messageData := utility.StructToMap(data.Data)

		his := &model.History{
			CreatedAt: time.Now(),
			Sender:    "system",
			ThreadID:  threadID,
			Type:      messageData["type"].(string),
		}
		switch his.Type {
		case "custom", "model_training_result":
			var res any
			if err := json.Unmarshal([]byte(messageData["content"].(string)), &res); err != nil {
				return err
			}
			his.Data = gtype.Wrap(res)
		case "message", "ai":
			his.Content = messageData["content"].(string)
		case "tool":
			his.Data = gtype.Wrap(messageData["content"])
		}
		if err := a.historyRepo.Create(ctx, his); err != nil {
			return err
		}
		return nil
	}
}

func (a *aiService) SchemaAnalyze(c echo.Context, req dto.ETL) (api.IResponse, error) {
	schema, err := a.schemaExtractService.ExtractSchemaInternal(req.ExtractSchema)
	if err != nil {
		return nil, err
	}
	tb := schema.Tables[req.Table]
	if tb == nil {
		return nil, errors.BadRequest("table %s not found in schema", req.Table)
	}
	ctx := c.Request().Context()
	w := c.Response()
	sseChan, closeChan, err := a.aiAdapter.SchemaAnalyze(ctx, ai.SchemaAnalysis{ETL: req.ToAIRequest(tb.Columns)})
	if err != nil {
		slog.ErrorContext(ctx, "error when call aiAdapter.SchemaAnalyze", "error", err)
		return nil, err
	}
	return sseWrite(w, sseChan, closeChan, a.historyHandler(ctx, req.ThreadID))
}

func (a *aiService) CodeClean(c echo.Context, req dto.CodeClean) (api.IResponse, error) {
	ctx := c.Request().Context()
	w := c.Response()
	sseChan, closeChan, err := a.aiAdapter.CodeClean(ctx, req.ToAIRequest())
	if err != nil {
		slog.ErrorContext(ctx, "error when call aiAdapter.FeatureSelect", "error", err)
		return nil, err
	}
	return sseWrite(w, sseChan, closeChan, a.historyHandler(ctx, req.ThreadID))
}

func (a *aiService) ETL(c echo.Context, req dto.ETL) (api.IResponse, error) {
	schema, err := a.schemaExtractService.ExtractSchemaInternal(req.ExtractSchema)
	if err != nil {
		return nil, err
	}
	tb := schema.Tables[req.Table]
	if tb == nil {
		return nil, errors.BadRequest("table %s not found in schema", req.Table)
	}
	ctx := c.Request().Context()
	w := c.Response()
	sseChan, closeChan, err := a.aiAdapter.ETL(ctx, req.ToAIRequest(tb.Columns))
	if err != nil {
		slog.ErrorContext(ctx, "error when call aiAdapter.ETL", "error", err)
		return nil, err
	}
	return sseWrite(w, sseChan, closeChan, a.historyHandler(ctx, req.ThreadID))
}

func (a *aiService) FeatureSelect(c echo.Context, req dto.FeatureSelect) (api.IResponse, error) {
	ctx := c.Request().Context()
	w := c.Response()

	sseChan, closeChan, err := a.aiAdapter.FeatureSelect(ctx, req.ToAIRequest())
	if err != nil {
		slog.ErrorContext(ctx, "error when call aiAdapter.FeatureSelect", "error", err)
		return nil, err
	}
	his := &model.History{
		CreatedAt: time.Now(),
		Sender:    "user",
		ThreadID:  req.ThreadID,
		Type:      "message",
		Content:   req.Message,
	}
	if err := a.historyRepo.Create(ctx, his); err != nil {
		return nil, err
	}
	return sseWrite(w, sseChan, closeChan, a.historyHandler(ctx, req.ThreadID))
}

func (a *aiService) Explain(c echo.Context, req dto.ExplainModel) (api.IResponse, error) {
	ctx := c.Request().Context()
	w := c.Response()

	sseChan, closeChan, err := a.aiAdapter.Explain(ctx, req.ToAIRequest())
	if err != nil {
		slog.ErrorContext(ctx, "error when call aiAdapter.Explain", "error", err)
		return nil, err
	}
	return sseWrite(w, sseChan, closeChan, a.historyHandler(ctx, req.ThreadID))
}

func (a *aiService) TrainModelAgent(c echo.Context, req dto.TrainModelAgent) (api.IResponse, error) {
	ctx := c.Request().Context()
	w := c.Response()

	sseChan, closeChan, err := a.aiAdapter.TrainModelAgent(ctx, req.ToAIRequest())
	if err != nil {
		slog.ErrorContext(ctx, "error when call aiAdapter.TrainModelAgent", "error", err)
		return nil, err
	}
	his := &model.History{
		CreatedAt: time.Now(),
		Sender:    "user",
		ThreadID:  req.ThreadID,
		Type:      "message",
		Content:   req.Message,
	}
	if err := a.historyRepo.Create(ctx, his); err != nil {
		return nil, err
	}
	return sseWrite(w, sseChan, closeChan, a.historyHandler(ctx, req.ThreadID))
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
