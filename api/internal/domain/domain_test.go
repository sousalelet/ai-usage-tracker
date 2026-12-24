package domain

import (
	"testing"
	"time"
)

func TestParseAndValidateEvent(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		body       string
		wantErrors int
		wantFields []string
	}{
		{
			name:       "evento válido",
			body:       `{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123","tool":"devin","quantity":12.5,"cost_usd":28.13,"timestamp":"2026-12-15T10:30:00Z"}`,
			wantErrors: 0,
		},
		{
			name:       "custo zero é permitido",
			body:       `{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123","tool":"copilot","quantity":1,"cost_usd":0,"timestamp":"2026-12-15T10:30:00-03:00"}`,
			wantErrors: 0,
		},
		{
			name:       "quantity zero é inválido",
			body:       `{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123","tool":"devin","quantity":0,"cost_usd":1,"timestamp":"2026-12-15T10:30:00Z"}`,
			wantErrors: 1,
			wantFields: []string{"quantity"},
		},
		{
			name:       "múltiplos erros e tipos errados retornados juntos",
			body:       `{"event_id":"nao-uuid","developer_id":"","tool":"chatgpt","quantity":"dez","cost_usd":-2,"timestamp":"2026-12-25T10:30:00Z"}`,
			wantErrors: 6,
			wantFields: []string{"event_id", "developer_id", "tool", "quantity", "cost_usd", "timestamp"},
		},
		{
			name:       "objeto vazio retorna todos obrigatórios",
			body:       `{}`,
			wantErrors: 6,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ev, errs := ParseAndValidateEvent([]byte(tt.body), now)
			if len(errs) != tt.wantErrors {
				t.Fatalf("esperava %d erros, veio %d: %+v", tt.wantErrors, len(errs), errs)
			}
			for _, field := range tt.wantFields {
				found := false
				for _, e := range errs {
					if e.Field == field {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("esperava erro no campo %q, veio %+v", field, errs)
				}
			}
			if tt.wantErrors == 0 && ev.Timestamp.Location() != time.UTC {
				t.Errorf("esperava timestamp em UTC, veio %v", ev.Timestamp.Location())
			}
		})
	}
}

func TestBuildSummaryPrecision(t *testing.T) {
	t1 := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 12, 15, 10, 30, 0, 0, time.UTC)

	events := []Event{
		{EventID: "1", DeveloperID: "dev-123", Tool: "devin", Quantity: 1.5, CostUSD: 0.1, Timestamp: t1},
		{EventID: "2", DeveloperID: "dev-123", Tool: "devin", Quantity: 2.5, CostUSD: 0.2, Timestamp: t2},
	}

	sum := BuildSummary("dev-123", "2026-12", events)

	if sum.TotalCostUSD != 0.3 {
		t.Errorf("esperava TotalCostUSD=0.3, veio %v", sum.TotalCostUSD)
	}
	if sum.TotalEvents != 2 {
		t.Errorf("esperava TotalEvents=2, veio %d", sum.TotalEvents)
	}
	if sum.LastActivity != "2026-12-15T10:30:00Z" {
		t.Errorf("esperava LastActivity=2026-12-15T10:30:00Z, veio %s", sum.LastActivity)
	}
	if sum.ByTool["devin"].Quantity != 4 {
		t.Errorf("esperava quantity=4, veio %v", sum.ByTool["devin"].Quantity)
	}
}
