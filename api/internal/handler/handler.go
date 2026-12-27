// package handler traduz HTTP <-> service
package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/sousalelet/ai-usage-tracker/api/internal/domain"
	"github.com/sousalelet/ai-usage-tracker/api/internal/service"
)

const (
	defaultLimit = 20
	maxLimit     = 100
	maxBody      = 64 << 10 // 64 KB
)

type Handler struct {
	usage *service.Usage
	ping  func(context.Context) error
	now   func() time.Time // injetável para os testes
}

func New(usage *service.Usage, ping func(context.Context) error, now func() time.Time) http.Handler {
	h := &Handler{usage, ping, now}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /events", h.createEvent)
	mux.HandleFunc("GET /developers/{id}/events", h.listEvents)
	mux.HandleFunc("GET /developers/{id}/summary", h.summary)
	mux.HandleFunc("GET /health", h.health)
	return logRequests(mux)
}

func (h *Handler) createEvent(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		writeError(w, http.StatusBadRequest, "body", "não foi possível ler o JSON (limite de 64 KB)")
		return
	}
	event, errs := domain.ParseAndValidateEvent(body, h.now())
	if len(errs) > 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"errors": errs})
		return
	}
	if err := h.usage.Record(r.Context(), event); err != nil {
		h.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, event)
}

func (h *Handler) listEvents(w http.ResponseWriter, r *http.Request) {
	limit := defaultLimit
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > maxLimit {
			writeError(w, http.StatusBadRequest, "limit", "deve ser um inteiro entre 1 e 100")
			return
		}
		limit = n
	}
	events, next, err := h.usage.Events(r.Context(), r.PathValue("id"), limit, r.URL.Query().Get("next_token"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Items     []domain.Event `json:"items"`
		NextToken string         `json:"next_token,omitempty"`
	}{events, next})
}

func (h *Handler) summary(w http.ResponseWriter, r *http.Request) {
	month := r.URL.Query().Get("month")
	if month == "" {
		month = h.now().UTC().Format("2006-01")
	} else if _, err := time.Parse("2006-01", month); err != nil {
		writeError(w, http.StatusBadRequest, "month", "deve estar no formato AAAA-MM")
		return
	}
	s, err := h.usage.Summary(r.Context(), r.PathValue("id"), month)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := h.ping(ctx); err != nil {
		slog.Error("health check falhou", "error", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// fail converte erros do service em status HTTP. Detalhes internos vão só para o log.
func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, service.ErrDuplicate):
		writeError(w, http.StatusConflict, "event_id", err.Error())
	case errors.Is(err, service.ErrNotFound):
		writeError(w, http.StatusNotFound, "developer_id", err.Error())
	case errors.Is(err, service.ErrInvalidToken):
		writeError(w, http.StatusBadRequest, "next_token", err.Error())
	default:
		slog.Error("erro interno", "method", r.Method, "path", r.URL.Path, "error", err)
		writeError(w, http.StatusInternalServerError, "server", "erro interno")
	}
}

func writeError(w http.ResponseWriter, status int, field, msg string) {
	writeJSON(w, status, map[string]any{"errors": []domain.FieldError{{Field: field, Message: msg}}})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Warn("falha ao escrever resposta", "error", err)
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{w, http.StatusOK}
		next.ServeHTTP(rec, r)
		slog.Info("request", "method", r.Method, "path", r.URL.Path,
			"status", rec.status, "duration_ms", time.Since(start).Milliseconds())
	})
}
