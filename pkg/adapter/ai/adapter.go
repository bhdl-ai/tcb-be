package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/samber/do/v2"

	"tcb-be/pkg/common/errors"
	"tcb-be/pkg/config"
)

type Adapter interface {
	FeatureSelect(ctx context.Context, data FeatureSelection) (chan SSE, chan struct{}, error)
	History(ctx context.Context, req ListHistory) (*HistoryResponse, error)
	TrainModelAgent(ctx context.Context, data TrainModelAgent) (chan SSE, chan struct{}, error)
	Explain(ctx context.Context, data ExplainModel) (chan SSE, chan struct{}, error)
	ETL(ctx context.Context, data ETL) (chan SSE, chan struct{}, error)
	FeedBack(ctx context.Context, data FeedBack) (any, error)
	Inference(ctx context.Context, data Inference) (any, error)
	Info(ctx context.Context) (*InfoResponse, error)
	SchemaAnalyze(ctx context.Context, data SchemaAnalysis) (chan SSE, chan struct{}, error)
	CodeClean(ctx context.Context, data CodeClean) (chan SSE, chan struct{}, error)
}

const (
	historyEndpoint            = "/history"
	selectFeatureAgentEndpoint = "/select_feature_agent/stream"
	trainModelAgentEndpoint    = "/train_model_agent/stream"
	feedBackEndpoint           = "/feedback"
	inferenceEndpoint          = "/inference"
	infoEndpoint               = "/info"
	explainEndpoint            = "/explain_model_agent/stream"
	etlEndpoint                = "/etl/clean/stream"
	schemaAnalyzeEndpoint      = "/etl/schema_analysis_agent/stream"
	codeCleanEndpoint          = "/etl/get_code_cleaning/stream"
)

type aiAdapter struct {
	conf   config.AI
	client *http.Client
}

func NewAdapter(di do.Injector) (Adapter, error) {
	return &aiAdapter{
		conf:   do.MustInvoke[config.AI](di),
		client: &http.Client{},
	}, nil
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
	req, err := http.NewRequestWithContext(ctx, method, url, reader)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("status code : %v", resp.StatusCode)
	}
	var result T
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, errors.New("error decoding AI service response")
	}
	return &result, nil
}

func (a *aiAdapter) History(ctx context.Context, req ListHistory) (*HistoryResponse, error) {
	url := a.conf.BaseURL + historyEndpoint
	return sendRequest[HistoryResponse](ctx, a.client, http.MethodPost, url, req)
}

func sendSSERequest(ctx context.Context, client *http.Client, method, url string, data any) (chan SSE, chan struct{}, error) {
	var reader io.Reader
	if data != nil {
		reqRaw, err := json.Marshal(data)
		if err != nil {
			return nil, nil, err
		}
		reader = bytes.NewBuffer(reqRaw)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, reader)
	if err != nil {
		return nil, nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, nil, errors.New("status code : %v", resp.StatusCode)
	}

	sseChan := make(chan SSE, 100)
	doneChan := make(chan struct{})

	go func() {
		defer close(sseChan)
		defer close(doneChan)
		reader := bufio.NewReader(resp.Body)
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				if err == io.EOF {
					break
				}
				return
			}
			line = strings.TrimPrefix(line, "data: ")
			if len(line) == 0 || line == "\n" {
				continue
			}
			if line == "[DONE]\n" {
				break
			}
			var now SSE
			if err := json.Unmarshal([]byte(line), &now); err != nil {
				return
			}
			sseChan <- now
		}
	}()

	return sseChan, doneChan, nil
}

func (a *aiAdapter) FeatureSelect(ctx context.Context, data FeatureSelection) (chan SSE, chan struct{}, error) {
	url := a.conf.BaseURL + selectFeatureAgentEndpoint
	return sendSSERequest(ctx, a.client, http.MethodPost, url, data)
}

func (a *aiAdapter) TrainModelAgent(ctx context.Context, data TrainModelAgent) (chan SSE, chan struct{}, error) {
	url := a.conf.BaseURL + trainModelAgentEndpoint
	return sendSSERequest(ctx, a.client, http.MethodPost, url, data)
}

func (a *aiAdapter) FeedBack(ctx context.Context, data FeedBack) (any, error) {
	url := a.conf.BaseURL + feedBackEndpoint
	return sendRequest[any](ctx, a.client, http.MethodPost, url, data)
}

func (a *aiAdapter) Inference(ctx context.Context, data Inference) (any, error) {
	url := a.conf.BaseURL + inferenceEndpoint
	return sendRequest[any](ctx, a.client, http.MethodPost, url, data)
}

func (a *aiAdapter) Info(ctx context.Context) (*InfoResponse, error) {
	url := a.conf.BaseURL + infoEndpoint
	return sendRequest[InfoResponse](ctx, a.client, http.MethodGet, url, nil)
}

func (a *aiAdapter) Explain(ctx context.Context, data ExplainModel) (chan SSE, chan struct{}, error) {
	url := a.conf.BaseURL + explainEndpoint
	return sendSSERequest(ctx, a.client, http.MethodPost, url, data)
}

func (a *aiAdapter) ETL(ctx context.Context, data ETL) (chan SSE, chan struct{}, error) {
	url := a.conf.BaseURL + etlEndpoint
	return sendSSERequest(ctx, a.client, http.MethodPost, url, data)
}

func (a *aiAdapter) SchemaAnalyze(ctx context.Context, data SchemaAnalysis) (chan SSE, chan struct{}, error) {
	url := a.conf.BaseURL + schemaAnalyzeEndpoint
	return sendSSERequest(ctx, a.client, http.MethodPost, url, data)
}

func (a *aiAdapter) CodeClean(ctx context.Context, data CodeClean) (chan SSE, chan struct{}, error) {
	url := a.conf.BaseURL + codeCleanEndpoint
	return sendSSERequest(ctx, a.client, http.MethodPost, url, data)
}
