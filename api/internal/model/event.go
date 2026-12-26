package model

import (
	"errors"
	"time"
)

var (
	ErrDuplicateEvent = errors.New("event_id already exists")
	ErrInvalidCursor  = errors.New("invalid pagination cursor")
)

const (
	ToolDevin   = "devin"
	ToolCopilot = "copilot"
	ToolBedrock = "bedrock"
)

type Event struct {
	EventID     string  `json:"event_id"`
	DeveloperID string  `json:"developer_id,omitempty"`
	Tool        string  `json:"tool"`
	Quantity    float64 `json:"quantity"`
	CostUSD     float64 `json:"cost_usd"`
	Timestamp   string  `json:"timestamp"`
}

type ValidationError struct {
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
	LastActivity *time.Time             `json:"last_activity"`
}

type EventPage struct {
	Items     []Event `json:"items"`
	NextToken string  `json:"next_token,omitempty"`
}
