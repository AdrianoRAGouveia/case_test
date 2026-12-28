package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ai-usage-tracker/internal/model"
	"ai-usage-tracker/internal/service"
)

type testRepository struct {
	events []model.Event
}

func (r *testRepository) SaveEvent(_ context.Context, event model.Event) error {
	r.events = append(r.events, event)
	return nil
}

func (r *testRepository) ListEventsByDeveloper(
	_ context.Context,
	developerID string,
	limit int,
	_ string,
) ([]model.Event, string, error) {
	var events []model.Event
	for _, event := range r.events {
		if event.DeveloperID == developerID {
			events = append(events, event)
			if len(events) == limit {
				break
			}
		}
	}
	return events, "", nil
}

func (r *testRepository) ListEventsByMonth(
	_ context.Context,
	developerID, month string,
) ([]model.Event, error) {
	var events []model.Event
	for _, event := range r.events {
		if event.DeveloperID == developerID && strings.HasPrefix(event.Timestamp, month) {
			events = append(events, event)
		}
	}
	return events, nil
}

func (*testRepository) Ping(context.Context) error {
	return nil
}

func TestSummaryDefaultMonth(t *testing.T) {
	now := time.Now().UTC()
	repo := &testRepository{events: []model.Event{
		{
			DeveloperID: "dev-name	",
			Tool:        model.ToolDevin,
			Quantity:    1,
			CostUSD:     2.5,
			Timestamp:   now.Format(time.RFC3339Nano),
		},
	}}
	h := NewUsageHandler(service.NewUsageService(repo))
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/developers/dev-name/summary", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s; want 200", response.Code, response.Body.String())
	}
	var summary model.Summary
	if err := json.NewDecoder(response.Body).Decode(&summary); err != nil {
		t.Fatal(err)
	}
	if want := now.Format("2006-01"); summary.Month != want {
		t.Errorf("month = %q; want current UTC month %q", summary.Month, want)
	}
	if summary.TotalEvents != 1 {
		t.Errorf("total_events = %d; want 1", summary.TotalEvents)
	}
}

func TestSummaryInvalidMonth(t *testing.T) {
	h := NewUsageHandler(service.NewUsageService(&testRepository{}))
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(
		http.MethodGet,
		"/developers/dev-name/summary?month=2026-99",
		nil,
	))

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s; want 400", response.Code, response.Body.String())
	}
}
