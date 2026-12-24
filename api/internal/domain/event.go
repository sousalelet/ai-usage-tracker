package domain

import "time"

var ValidTools = map[string]bool{
	"devin":   true,
	"copilot": true,
	"bedrock": true,
}

type Event struct {
	EventID     string    `json:"event_id"`
	DeveloperID string    `json:"developer_id"`
	Tool        string    `json:"tool"`
	Quantity    float64   `json:"quantity"`
	CostUSD     float64   `json:"cost_usd"`
	Timestamp   time.Time `json:"timestamp"`
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ToolSummary struct {
	Quantity float64 `json:"quantity"`
	CostUSD  float64 `json:"cost_usd"`
	Events   int     `json:"events"`
}

type Summary struct {
	DeveloperID  string                 `json:"developer_id"`
	Month        string                 `json:"month"`
	TotalCostUSD float64                `json:"total_cost_usd"`
	TotalEvents  int                    `json:"total_events"`
	ByTool       map[string]ToolSummary `json:"by_tool"`
	LastActivity string                 `json:"last_activity"`
}
