package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"ai-usage-tracker/internal/model"
)

type fakeRepository struct {
	events []model.Event
}

func (r *fakeRepository) SaveEvent(_ context.Context, event model.Event) error {
	r.events = append(r.events, event)
	return nil
}

func (r *fakeRepository) ListEventsByDeveloper(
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

func (r *fakeRepository) ListEventsByMonth(
	_ context.Context,
	developerID, month string,
) ([]model.Event, error) {
	var events []model.Event
	for _, event := range r.events {
		if event.DeveloperID == developerID && len(event.Timestamp) >= 7 && event.Timestamp[:7] == month {
			events = append(events, event)
		}
	}
	return events, nil
}

func (*fakeRepository) Ping(context.Context) error {
	return nil
}

func newTestService(repo *fakeRepository) *UsageService {
	svc := NewUsageService(repo)
	svc.now = func() time.Time {
		return time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	}
	return svc
}

func validEvent(tool, timestamp string) model.Event {
	return model.Event{
		EventID:     "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
		DeveloperID: "dev-name",
		Tool:        tool,
		Quantity:    12.5,
		CostUSD:     28.13,
		Timestamp:   timestamp,
	}
}

func TestRecordEvent(t *testing.T) {
	for _, tool := range []string{model.ToolDevin, model.ToolCopilot, model.ToolBedrock} {
		t.Run(tool, func(t *testing.T) {
			repo := &fakeRepository{}
			event := validEvent(tool, "2026-12-15T07:30:00-03:00")
			event.CostUSD = 0
			errs, err := newTestService(repo).RecordEvent(
				context.Background(),
				event,
			)
			if err != nil || len(errs) != 0 {
				t.Fatalf("RecordEvent() = %v, %v; want no validation errors", errs, err)
			}
			if len(repo.events) != 1 {
				t.Fatalf("stored %d events; want 1", len(repo.events))
			}
			got, err := time.Parse(time.RFC3339Nano, repo.events[0].Timestamp)
			if err != nil || !got.Equal(time.Date(2026, 12, 15, 10, 30, 0, 0, time.UTC)) {
				t.Fatalf("stored timestamp = %q, err = %v", repo.events[0].Timestamp, err)
			}
		})
	}
}

func TestValidateEventErrors(t *testing.T) {
	event := validEvent("tool-X", "2099-01-01T00:00:00Z")
	event.EventID = "not-a-uuid"
	event.DeveloperID = ""
	event.Quantity = 0
	event.CostUSD = -1

	errs := newTestService(&fakeRepository{}).ValidateEvent(event)
	wantFields := []string{"event_id", "developer_id", "tool", "quantity", "cost_usd", "timestamp"}
	if len(errs) != len(wantFields) {
		t.Fatalf("got %d errors (%+v); want %d", len(errs), errs, len(wantFields))
	}
	for i, field := range wantFields {
		if errs[i].Field != field {
			t.Errorf("error %d is for %q; want %q", i, errs[i].Field, field)
		}
	}
}

func TestRecordEventRejectsUnknownTool(t *testing.T) {
	repo := &fakeRepository{}
	errs := newTestService(repo).ValidateEvent(validEvent("tool-A", "2026-12-15T10:30:00Z"))
	if len(errs) != 1 || errs[0].Field != "tool" {
		t.Fatalf("validation errors = %+v; want only tool error", errs)
	}
	if len(repo.events) != 0 {
		t.Fatal("invalid event was stored")
	}
}

func TestGetSummary(t *testing.T) {
	repo := &fakeRepository{events: []model.Event{
		{DeveloperID: "dev-name", Tool: model.ToolDevin, Quantity: 1.5, CostUSD: 0.1, Timestamp: "2026-12-10T00:00:00Z"},
		{DeveloperID: "dev-name", Tool: model.ToolDevin, Quantity: 2, CostUSD: 0.2, Timestamp: "2026-12-15T00:00:00Z"},
		{DeveloperID: "dev-name", Tool: model.ToolCopilot, Quantity: 30, CostUSD: 1, Timestamp: "2026-12-02T00:00:00Z"},
	}}
	svc := newTestService(repo)

	summary, err := svc.GetSummary(context.Background(), "dev-name", "2026-12")
	if err != nil {
		t.Fatal(err)
	}
	if summary.TotalEvents != 3 || summary.TotalCostUSD != 1.3 {
		t.Fatalf("unexpected totals: %+v", summary)
	}
	if got := summary.ByTool[model.ToolDevin]; got.Quantity != 3.5 || got.CostUSD != 0.3 || got.Events != 2 {
		t.Fatalf("unexpected devin summary: %+v", got)
	}
	if got := summary.ByTool[model.ToolBedrock]; got != (model.ToolSummary{}) {
		t.Fatalf("unused tool summary = %+v; want zero values", got)
	}
	if len(summary.ByTool) != 3 {
		t.Fatalf("tool summaries = %d; want all 3 tools", len(summary.ByTool))
	}
	if summary.LastActivity == nil || !summary.LastActivity.Equal(time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected last activity: %v", summary.LastActivity)
	}

	emptyMonth, err := svc.GetSummary(context.Background(), "dev-name", "2026-11")
	if err != nil || emptyMonth.TotalEvents != 0 || emptyMonth.LastActivity != nil {
		t.Fatalf("empty month summary = %+v, %v", emptyMonth, err)
	}
	if _, err := svc.GetSummary(context.Background(), "unknown", "2026-12"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown developer error = %v; want ErrNotFound", err)
	}
}
