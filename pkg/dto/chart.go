package dto

import "tcb-be/pkg/enum"

type GetCharts struct {
	Charts []GetChart `json:"charts"`
}

type GetChart struct {
	Name    string   `json:"name" default:"example-name"`
	Feature []string `json:"feature"`
}

type ChartData struct {
	Name    string           `json:"name"`
	Feature []string         `json:"feature"`
	Data    [][]any          `json:"data"`
	Type    []enum.ChartType `json:"type"`
}
