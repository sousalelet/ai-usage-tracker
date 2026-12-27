package handler

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sousalelet/ai-usage-tracker/api/internal/domain"
	"github.com/sousalelet/ai-usage-tracker/api/internal/service"
)

// fakeRepo substitui o DynamoDB nos testes.
type fakeRepo struct{ saveErr error }

func (f fakeRepo) Save(context.Context, domain.Event) error { return f.saveErr }
func (f fakeRepo) List(context.Context, string, int, string) ([]domain.Event, string, error) {
	return nil, "", nil
}
func (f fakeRepo) ByMonth(context.Context, string, string) ([]domain.Event, error) { return nil, nil }

func TestStatusCodes(t *testing.T) {
	const ok = `{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"d","tool":"devin","quantity":1,"cost_usd":1,"timestamp":"2026-12-01T00:00:00Z"}`
	tests := []struct {
		name, method, url, body string
		saveErr                 error
		want                    int
	}{
		{"criado", "POST", "/events", ok, nil, 201},
		{"duplicado", "POST", "/events", ok, service.ErrDuplicate, 409},
		{"inválido", "POST", "/events", `{}`, nil, 400},
		{"json quebrado", "POST", "/events", `{`, nil, 400},
		{"mês inválido", "GET", "/developers/d/summary?month=abc", "", nil, 400},
		{"limit acima do máximo", "GET", "/developers/d/events?limit=101", "", nil, 400},
		{"developer sem dados", "GET", "/developers/d/summary", "", nil, 404},
	}
	now := func() time.Time { return time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC) }
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := New(service.NewUsage(fakeRepo{tc.saveErr}), func(context.Context) error { return nil }, now)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), tc.method, tc.url, strings.NewReader(tc.body)))
			if rec.Code != tc.want {
				t.Errorf("status = %d, queria %d (%s)", rec.Code, tc.want, rec.Body)
			}
		})
	}
}
