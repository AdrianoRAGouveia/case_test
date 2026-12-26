package service

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"ai-usage-tracker/internal/model"
	"github.com/google/uuid"
)

var ErrNotFound = errors.New("no events found")

var validTools = map[string]bool{
	model.ToolDevin:   true,
	model.ToolCopilot: true,
	model.ToolBedrock: true,
}

type Repository interface {
	SaveEvent(context.Context, model.Event) error
	ListEventsByDeveloper(context.Context, string, int, string) ([]model.Event, string, error)
	ListEventsByMonth(context.Context, string, string) ([]model.Event, error)
	Ping(context.Context) error
}

type UsageService struct {
	repo Repository
	now  func() time.Time
}

func NewUsageService(repo Repository) *UsageService {
	return &UsageService{repo: repo, now: time.Now}
}

func (s *UsageService) ValidateEvent(event model.Event) []model.ValidationError {
	var errs []model.ValidationError

	if strings.TrimSpace(event.EventID) == "" {
		errs = append(errs, model.ValidationError{Field: "event_id", Message: "é obrigatório"})
	} else if _, err := uuid.Parse(event.EventID); err != nil {
		errs = append(errs, model.ValidationError{Field: "event_id", Message: "deve ser um UUID válido"})
	}

	if strings.TrimSpace(event.DeveloperID) == "" {
		errs = append(errs, model.ValidationError{Field: "developer_id", Message: "é obrigatório"})
	}

	if !validTools[event.Tool] {
		errs = append(errs, model.ValidationError{Field: "tool", Message: "deve ser um de: devin, copilot, bedrock"})
	}
	if event.Quantity <= 0 {
		errs = append(errs, model.ValidationError{Field: "quantity", Message: "deve ser maior que 0"})
	}
	if event.CostUSD < 0 {
		errs = append(errs, model.ValidationError{Field: "cost_usd", Message: "deve ser maior ou igual a 0"})
	}

	if strings.TrimSpace(event.Timestamp) == "" {
		errs = append(errs, model.ValidationError{Field: "timestamp", Message: "é obrigatório"})
	} else if timestamp, err := time.Parse(time.RFC3339Nano, event.Timestamp); err != nil {
		errs = append(errs, model.ValidationError{Field: "timestamp", Message: "deve estar no formato ISO-8601/RFC3339"})
	} else if timestamp.After(s.now()) {
		errs = append(errs, model.ValidationError{Field: "timestamp", Message: "não pode estar no futuro"})
	}

	return errs
}

func (s *UsageService) RecordEvent(ctx context.Context, event model.Event) ([]model.ValidationError, error) {
	if errs := s.ValidateEvent(event); len(errs) != 0 {
		return errs, nil
	}
	timestamp, err := time.Parse(time.RFC3339Nano, event.Timestamp)
	if err != nil {
		return nil, err
	}
	event.Timestamp = timestamp.UTC().Format("2006-01-02T15:04:05.000000000Z")
	event.DeveloperID = strings.TrimSpace(event.DeveloperID)

	if err := s.repo.SaveEvent(ctx, event); err != nil {
		return nil, err
	}
	return nil, nil
}

func (s *UsageService) ListEvents(
	ctx context.Context,
	developerID string,
	limit int,
	nextToken string,
) (model.EventPage, error) {
	if limit < 1 || limit > 100 {
		return model.EventPage{}, errors.New("limit must be between 1 and 100")
	}
	events, token, err := s.repo.ListEventsByDeveloper(ctx, developerID, limit, nextToken)
	if err != nil {
		return model.EventPage{}, err
	}
	if len(events) == 0 && nextToken == "" {
		return model.EventPage{}, ErrNotFound
	}
	return model.EventPage{Items: events, NextToken: token}, nil
}

func (s *UsageService) GetSummary(ctx context.Context, developerID, month string) (model.Summary, error) {
	if _, err := time.Parse("2006-01", month); err != nil {
		return model.Summary{}, errors.New("month must be in YYYY-MM format")
	}
	existing, _, err := s.repo.ListEventsByDeveloper(ctx, developerID, 1, "")
	if err != nil {
		return model.Summary{}, err
	}
	if len(existing) == 0 {
		return model.Summary{}, ErrNotFound
	}

	events, err := s.repo.ListEventsByMonth(ctx, developerID, month)
	if err != nil {
		return model.Summary{}, err
	}
	return BuildSummary(developerID, month, events), nil
}

func BuildSummary(developerID, month string, events []model.Event) model.Summary {
	byTool := map[string]model.ToolSummary{
		model.ToolDevin:   {},
		model.ToolCopilot: {},
		model.ToolBedrock: {},
	}
	var totalCostUSD float64
	var lastActivity *time.Time

	for _, event := range events {
		totalCostUSD += event.CostUSD
		current := byTool[event.Tool]
		current.Quantity += event.Quantity
		current.CostUSD += event.CostUSD
		current.Events++
		byTool[event.Tool] = current

		if timestamp, err := time.Parse(time.RFC3339Nano, event.Timestamp); err == nil &&
			(lastActivity == nil || timestamp.After(*lastActivity)) {
			utcTimestamp := timestamp.UTC()
			lastActivity = &utcTimestamp
		}
	}

	for tool, summary := range byTool {
		summary.Quantity = round(summary.Quantity)
		summary.CostUSD = round(summary.CostUSD)
		byTool[tool] = summary
	}

	return model.Summary{
		DeveloperID:  developerID,
		Month:        month,
		TotalCostUSD: round(totalCostUSD),
		TotalEvents:  len(events),
		ByTool:       byTool,
		LastActivity: lastActivity,
	}
}

func (s *UsageService) Health(ctx context.Context) error {
	return s.repo.Ping(ctx)
}

func round(value float64) float64 {
	return math.Round(value*100) / 100
}
