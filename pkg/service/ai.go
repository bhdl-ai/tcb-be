package service

import (
	"log/slog"

	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"

	"tcb-be/pkg/adapter/ai"
	"tcb-be/pkg/common/api"
	"tcb-be/pkg/dto"
)

type AIService interface {
	FeatureSelect(c echo.Context, req ai.FeatureSelection) (api.IResponse, error)
}

type aiService struct {
	aiAdapter ai.Adapter
}

func NewAIService(di do.Injector) (AIService, error) {
	return &aiService{
		aiAdapter: do.MustInvoke[ai.Adapter](di),
	}, nil
}

// FeatureSelect godoc
//	@Summary		Feature Selection
//	@Description	Perform feature selection using AI
//	@ID				feature-select
//	@Tags			AI
//	@Accept			json
//	@Produce		text/event-stream
//	@Param			request	body		ai.FeatureSelection		true	"Feature Selection Request"
//	@Success		200		{object}	api.Response[string]	"Success Response"
//	@Failure		400		{object}	api.Response[string]	"Bad Request"
//	@Failure		500		{object}	api.Response[string]	"Internal Server Error"
//	@Router			/ai/feature-select [post]
func (a *aiService) FeatureSelect(c echo.Context, req ai.FeatureSelection) (api.IResponse, error) {
	ctx := c.Request().Context()
	w := c.Response()
	w.Header().Set(echo.HeaderContentType, "text/event-stream")
	w.Header().Set(echo.HeaderCacheControl, "no-cache")
	w.Header().Set(echo.HeaderConnection, "keep-alive")
	sseChan, closeChan, err := a.aiAdapter.FeatureSelect(ctx, req)
	if err != nil {
		slog.ErrorContext(ctx, "error when call aiAdapter.FeatureSelect", "error", err)
		return nil, err
	}
	for {
		select {
		case <-closeChan:
			return api.Success("ok"), nil
		case sse := <-sseChan:
			data := dto.SSE{
				Event: sse.Type,
				Data:  sse.Content,
			}
			if err := data.Write(w); err != nil {
				return nil, err
			}
			w.Flush()
		}
	}
}
