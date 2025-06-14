package dto

import "tcb-be/pkg/common/logic/query/pagination"

type ExtractSchema struct {
	Type    string `json:"type" validate:"required"`
	DSN     string `json:"dsn" validate:"required"`
	Catalog string `json:"catalog"`
	Schema  string `json:"schema"`
}

type ExtractTable struct {
	pagination.Page
	ExtractSchema
	Table string `json:"table" validate:"required"`
}

type Row map[string]any

type DBCol struct {
	TableName  string `json:"table_name"`
	ColumnName string `json:"column_name"`
	DataType   string `json:"data_type"`
}

type DBColMySQL struct {
	TableName  string `json:"table_name" gorm:"column:TABLE_NAME"`
	ColumnName string `json:"column_name" gorm:"column:COLUMN_NAME"`
	DataType   string `json:"data_type" gorm:"column:DATA_TYPE"`
}

type Schema struct {
	Name       string                  `json:"name"`
	TableNames []string                `json:"table_names"`
	Tables     map[string]*SchemaTable `json:"tables"`
}

type SchemaTable struct {
	Name    string  `json:"name"`
	Columns []DBCol `json:"columns"`
}
