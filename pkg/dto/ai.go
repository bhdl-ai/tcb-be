package dto

import (
	"tcb-be/pkg/adapter/ai"
	"tcb-be/pkg/enum"
)

type ExplainModel struct {
	Message    string `json:"message"`
	ThreadID   string `json:"thread_id" validate:"required"`
	CategoryID string `json:"category_id" validate:"required"`
	ProductID  string `json:"product_id" validate:"required"`
	CustomerID string `json:"customer_id" validate:"required"`
}

func (e ExplainModel) ToAIRequest() ai.ExplainModel {
	return ai.ExplainModel{
		Message:  e.Message,
		Model:    enum.DefaultModel,
		ThreadID: e.ThreadID,
		UserID:   "",
		AgentConfig: map[string]any{
			"spicy_level": 0.8,
		},
		CategoryConfig: map[string]any{
			"category_id": e.CategoryID,
		},
		StreamTokens: true,
		ModelExplainConfig: map[string]any{
			"product_id": e.ProductID,
			"user_id":    e.CustomerID,
		},
	}
}

//	{
//	 "message": "",
//	 "model": "gpt-4o-mini",
//	 "thread_id": "f883ad6b-71f6-4ff1-ae62-b0a43259dd88",
//	 "user_id": "845e4931-500e-4350-b22f-82d4a67cbce5",
//	 "agent_config": {
//	   "spicy_level": 0.8
//	 },
//	 "category_config": {
//	   "category_id": "CreditCard"
//	 },
//	 "stream_tokens": true
//	}
type FeatureSelect struct {
	ThreadID   string `json:"thread_id" validate:"required"`
	Message    string `json:"message"`
	CategoryID string `json:"category_id" validate:"required"`
}

func (f FeatureSelect) ToAIRequest() ai.FeatureSelection {
	return ai.FeatureSelection{
		Message:  f.Message,
		Model:    enum.DefaultModel,
		ThreadID: f.ThreadID,
		UserID:   "",
		AgentConfig: map[string]any{
			"spicy_level": 0.8,
		},
		CategoryConfig: map[string]any{
			"category_id": f.CategoryID,
		},
		StreamTokens: true,
	}
}

type TrainModelAgent struct {
	Message     string   `json:"message"`
	ThreadID    string   `json:"thread_id" validate:"required"`
	CategoryID  string   `json:"category_id" validate:"required"`
	FeatureList []string `json:"feature_list" validate:"required"`
}

func (t TrainModelAgent) ToAIRequest() ai.TrainModelAgent {
	return ai.TrainModelAgent{
		Message:  t.Message,
		Model:    enum.DefaultModel,
		ThreadID: t.ThreadID,
		UserID:   "",
		AgentConfig: map[string]any{
			"spicy_level": 0.8,
		},
		CategoryConfig: map[string]any{
			"category_id": t.CategoryID,
		},
		StreamTokens: true,
		ModelTrainingConfig: map[string]any{
			"feature_list":      t.FeatureList,
			"max_depth":         5,
			"min_samples_leaf":  1,
			"min_samples_split": 2,
		},
	}
}
