package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"

	"tcb-be/pkg/common/errors"
	"tcb-be/pkg/config"
)

type Adapter interface {
	History(ctx context.Context, req ListHistory) (History, error)
}

const (
	historyEndpoint = "/history"
)

type aiAdapter struct {
	conf   config.AI
	client *http.Client
}

func sendRequest[T any](ctx context.Context, client *http.Client, method, url string, data any) (*T, error) {
	var reader io.Reader
	if data != nil {
		reqRaw, err := json.Marshal(data)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewBuffer(reqRaw)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, reader)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("error from AI service: " + resp.Status)
	}
	var result T
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, errors.New("error decoding AI service response")
	}
	return &result, nil
}

func (a *aiAdapter) History(ctx context.Context, req ListHistory) (History, error) {
	url := a.conf.BaseURL + historyEndpoint
	return sendRequest[History](ctx, a.client, http.MethodPost, url, req)
}

func (a *aiAdapter) FeatureSelect(ctx context.Context, req FeatureSelection) (FeatureSelectionResponse, error) {
	url := a.conf.BaseURL + "/feature-select"
}
