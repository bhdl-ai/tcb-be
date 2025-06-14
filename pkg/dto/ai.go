package dto

import (
	"tcb-be/pkg/adapter/ai"
	"tcb-be/pkg/common/utility/tlf"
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

type ETL struct {
	ExtractSchema
	ThreadID string `json:"thread_id"`
	Table    string `json:"table" validate:"required"`
}

func (e ETL) ToAIRequest(cols []DBCol) ai.ETL {
	return ai.ETL{
		Catalog:  e.Catalog,
		DSN:      e.DSN,
		Schema:   e.Schema,
		Type:     e.Type,
		Table:    e.Table,
		ThreadID: e.ThreadID,
		Columns: tlf.Map(cols, func(col DBCol) ai.Col {
			return ai.Col{
				TableName:  col.TableName,
				ColumnName: col.ColumnName,
				DataType:   col.DataType,
			}
		}),
	}
}

type CodeClean struct {
	ThreadID   string `json:"thread_id"`
	CategoryID string `json:"category_id" validate:"required"`
	Config     ai.DataCleaningConfig
}

func (c CodeClean) ToAIRequest() ai.CodeClean {
	return ai.CodeClean{
		Message:  "",
		Model:    enum.DefaultModel,
		ThreadId: c.ThreadID,
		UserId:   "",
		AgentConfig: map[string]any{
			"spicy_level": 0.8,
		},
		CategoryConfig: map[string]any{
			"category_id": c.CategoryID,
		},
		StreamTokens:       true,
		DataCleaningConfig: c.Config,
	}
}
