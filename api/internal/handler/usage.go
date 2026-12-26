package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"ai-usage-tracker/internal/model"
	"ai-usage-tracker/internal/service"
)

var monthPattern = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)

type UsageHandler struct {
	svc *service.UsageService
}

func NewUsageHandler(svc *service.UsageService) *UsageHandler {
	return &UsageHandler{svc: svc}
}

func (h *UsageHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /events", h.PostEvent)
	mux.HandleFunc("GET /developers/{id}/events", h.GetEvents)
	mux.HandleFunc("GET /developers/{id}/summary", h.GetSummary)
	mux.HandleFunc("GET /health", h.Health)
}

func (h *UsageHandler) PostEvent(w http.ResponseWriter, r *http.Request) {
	var event model.Event
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&event); err != nil {
		writeValidationErrors(w, http.StatusBadRequest, []model.ValidationError{
			{Field: "body", Message: "JSON inválido"},
		})
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeValidationErrors(w, http.StatusBadRequest, []model.ValidationError{
			{Field: "body", Message: "deve conter um único objeto JSON"},
		})
		return
	}

	validationErrors, err := h.svc.RecordEvent(r.Context(), event)
	if len(validationErrors) > 0 {
		writeValidationErrors(w, http.StatusBadRequest, validationErrors)
		return
	}
	if errors.Is(err, model.ErrDuplicateEvent) {
		writeError(w, http.StatusConflict, "event_id já cadastrado")
		return
	}
	if err != nil {
		slog.Error("failed to record event", "error", err)
		writeError(w, http.StatusInternalServerError, "erro interno ao salvar evento")
		return
	}

	writeJSON(w, http.StatusCreated, event)
}

func (h *UsageHandler) GetEvents(w http.ResponseWriter, r *http.Request) {
	limit := 20
	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 100 {
			writeError(w, http.StatusBadRequest, "limit deve ser um número entre 1 e 100")
			return
		}
		limit = parsed
	}

	page, err := h.svc.ListEvents(
		r.Context(),
		r.PathValue("id"),
		limit,
		r.URL.Query().Get("next_token"),
	)
	if errors.Is(err, service.ErrNotFound) {
		writeError(w, http.StatusNotFound, "nenhum evento encontrado para este desenvolvedor")
		return
	}
	if errors.Is(err, model.ErrInvalidCursor) {
		writeError(w, http.StatusBadRequest, "next_token inválido")
		return
	}
	if err != nil {
		slog.Error("failed to list events", "developer_id", r.PathValue("id"), "error", err)
		writeError(w, http.StatusInternalServerError, "erro interno ao buscar eventos")
		return
	}

	writeJSON(w, http.StatusOK, page)
}

func (h *UsageHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	month := r.URL.Query().Get("month")
	if month == "" {
		month = time.Now().UTC().Format("2006-01")
	}
	if !monthPattern.MatchString(month) {
		writeError(w, http.StatusBadRequest, "month deve estar no formato YYYY-MM")
		return
	}

	developerID := r.PathValue("id")
	summary, err := h.svc.GetSummary(r.Context(), developerID, month)
	if errors.Is(err, service.ErrNotFound) {
		writeError(w, http.StatusNotFound, "nenhum evento encontrado para este desenvolvedor")
		return
	}
	if err != nil {
		slog.Error("failed to get summary", "developer_id", developerID, "month", month, "error", err)
		writeError(w, http.StatusInternalServerError, "erro interno ao buscar resumo")
		return
	}

	writeJSON(w, http.StatusOK, summary)
}

func (h *UsageHandler) Health(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Health(r.Context()); err != nil {
		slog.Error("health check failed", "error", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unhealthy"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeValidationErrors(w http.ResponseWriter, status int, validationErrors []model.ValidationError) {
	writeJSON(w, status, map[string]any{"errors": validationErrors})
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Error("failed to encode HTTP response", "error", err)
	}
}
