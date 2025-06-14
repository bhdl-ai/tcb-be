package ai

type SSE struct {
	Type    string
	Content any
}

type MessageContent struct {
	Type             string `json:"type"`
	Content          any    `json:"content"`
	ToolCalls        []any  `json:"tool_calls"`
	ToolCallID       any    `json:"tool_call_id"`
	RunID            string `json:"run_id"`
	ResponseMetadata any    `json:"response_metadata"`
	CustomData       any    `json:"custom_data"`
}

type ListHistory struct {
	ThreadID string `json:"thread_id"`
	AgentID  string `json:"agent_id"`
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
	Message        string         `json:"message"`
	Model          string         `json:"model"`
	ThreadID       string         `json:"thread_id"`
	UserID         string         `json:"user_id"`
	AgentConfig    map[string]any `json:"agent_config"`
	CategoryConfig map[string]any `json:"category_config"`
	StreamTokens   bool           `json:"stream_tokens"`
}

type FeatureSelectionResponse any

type TrainModelAgent struct {
	Message             string         `json:"message"`
	Model               string         `json:"model"`
	ThreadID            string         `json:"thread_id"`
	UserID              string         `json:"user_id"`
	AgentConfig         map[string]any `json:"agent_config"`
	CategoryConfig      map[string]any `json:"category_config"`
	StreamTokens        bool           `json:"stream_tokens"`
	ModelTrainingConfig map[string]any `json:"model_training_config"`
}

type FeedBack struct {
	RunID  string         `json:"run_id"`
	Key    string         `json:"key"`
	Score  float64        `json:"score"`
	KWArgs map[string]any `json:"kwargs"`
}

type Inference struct {
	ModelID        string   `json:"model_id"`
	CustomerIDList []string `json:"customer_id_list"`
}

type AgentInfo struct {
	Key         string `json:"key"`
	Description string `json:"description"`
}

type InfoResponse struct {
	Agents       []AgentInfo `json:"agents"`
	Models       []string    `json:"models"`
	DefaultAgent string      `json:"default_agent"`
	DefaultModel string      `json:"default_model"`
}

type ExplainModel struct {
	Message            string         `json:"message"`
	Model              string         `json:"model"`
	ThreadID           string         `json:"thread_id"`
	UserID             string         `json:"user_id"`
	AgentConfig        map[string]any `json:"agent_config"`
	CategoryConfig     map[string]any `json:"category_config"`
	StreamTokens       bool           `json:"stream_tokens"`
	ModelExplainConfig map[string]any `json:"model_explain_config"`
}

type Col struct {
	TableName  string `json:"table_name"`
	ColumnName string `json:"column_name"`
	DataType   string `json:"data_type"`
}
type ETL struct {
	Message  string `json:"message"`
	Catalog  string `json:"catalog"`
	DSN      string `json:"dsn"`
	Schema   string `json:"schema"`
	Type     string `json:"type"`
	Table    string `json:"table"`
	ThreadID string `json:"thread_id"`
	Columns  []Col  `json:"columns"`
}

type SchemaAnalysis struct {
	ETL
}

type ColumnInfo struct {
	ActualType    string   `json:"actual_type"`
	Description   string   `json:"description"`
	Patterns      []string `json:"patterns"`
	QualityIssues []string `json:"quality_issues"`
	SampleValues  []string `json:"sample_values"`
}

type DataCleaningConfig struct {
	ColumnInfo ColumnInfo `json:"column_info"`
	ColumnName string     `json:"column_name"`
	UserPrompt string     `json:"user_prompt"`
}

type CodeClean struct {
	Message            string             `json:"message"`
	Model              string             `json:"model"`
	ThreadId           string             `json:"thread_id"`
	UserId             string             `json:"user_id"`
	AgentConfig        map[string]any     `json:"agent_config"`
	CategoryConfig     map[string]any     `json:"category_config"`
	StreamTokens       bool               `json:"stream_tokens"`
	DataCleaningConfig DataCleaningConfig `json:"data_cleaning_config"`
}
