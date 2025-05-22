package log

import (
	"context"
	"github.com/labstack/echo/v4"
	"log/slog"
	"os"
)

type logHandler struct {
	slog.Handler
}

func (l *logHandler) Handle(ctx context.Context, r slog.Record) error {
	if rid, ok := ctx.Value(echo.HeaderXRequestID).(string); ok {
		r.Add("request_id", slog.StringValue(rid))
	}
	return l.Handler.Handle(ctx, r)
}

func Init() {
	h := &logHandler{
		Handler: slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
			AddSource: true,
		}),
	}
	slog.SetDefault(slog.New(h))
}
