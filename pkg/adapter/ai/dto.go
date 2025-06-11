package ai

type ListHistory struct {
	ThreadID string `json:"thread_id"`
}

type History any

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
