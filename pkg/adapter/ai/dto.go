package ai

type ListHistory struct {
	ThreadID string `json:"thread_id"`
}

type HistoryResponse struct {
	Messages []History `json:"messages"`
}
type History struct {
	Type             string `json:"type"`
	Content          string `json:"content"`
	ToolCalls        []any  `json:"tool_calls"`
	ToolCallID       string `json:"tool_call_id"`
	RunID            any    `json:"run_id"`
	ResponseMetadata any    `json:"response_metadata"`
	CustomData       any    `json:"custom_data"`
}

type FeatureSelection struct {
	Message       string         `json:"message"`
	Model         string         `json:"model"`
	ThreadID      string         `json:"thread_id"`
	UserID        string         `json:"user_id"`
	AgentConfig   map[string]any `json:"agent_config"`
	ProductConfig map[string]any `json:"product_config"`
	StreamTokens  bool           `json:"stream_tokens"`
}

type FeatureSelectionResponse any

type SSE struct {
	Type    string
	Content any
}
