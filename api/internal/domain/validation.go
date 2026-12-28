package domain

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
	"time"
)

var uuidRegex = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func ParseAndValidateEvent(body []byte, now time.Time) (Event, []FieldError) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil || raw == nil {
		return Event{}, []FieldError{{Field: "body", Message: "deve ser um objeto JSON válido"}}
	}

	var errs []FieldError
	var ev Event

	// event_id
	if s, ok, present := readString(raw, "event_id"); !present {
		errs = append(errs, FieldError{Field: "event_id", Message: "é obrigatório"})
	} else if !ok {
		errs = append(errs, FieldError{Field: "event_id", Message: "deve ser uma string"})
	} else {
		s = strings.TrimSpace(s)
		if !uuidRegex.MatchString(s) {
			errs = append(errs, FieldError{Field: "event_id", Message: "deve ser um UUID válido"})
		} else {
			ev.EventID = strings.ToLower(s)
		}
	}

	// developer_id
	if s, ok, present := readString(raw, "developer_id"); !present {
		errs = append(errs, FieldError{Field: "developer_id", Message: "é obrigatório"})
	} else if !ok {
		errs = append(errs, FieldError{Field: "developer_id", Message: "deve ser uma string"})
	} else {
		s = strings.TrimSpace(s)
		if s == "" {
			errs = append(errs, FieldError{Field: "developer_id", Message: "não pode ser vazio"})
		} else {
			ev.DeveloperID = s
		}
	}

	// tool
	if s, ok, present := readString(raw, "tool"); !present {
		errs = append(errs, FieldError{Field: "tool", Message: "é obrigatório"})
	} else if !ok {
		errs = append(errs, FieldError{Field: "tool", Message: "deve ser uma string"})
	} else if !ValidTools[s] {
		errs = append(errs, FieldError{Field: "tool", Message: "deve ser um de: devin, copilot, bedrock"})
	} else {
		ev.Tool = s
	}

	// quantity
	if n, ok, present := readFloat(raw, "quantity"); !present {
		errs = append(errs, FieldError{Field: "quantity", Message: "é obrigatório"})
	} else if !ok {
		errs = append(errs, FieldError{Field: "quantity", Message: "deve ser um número"})
	} else if n <= 0 {
		errs = append(errs, FieldError{Field: "quantity", Message: "deve ser maior que 0"})
	} else if n > 1e12 {
		errs = append(errs, FieldError{Field: "quantity", Message: "é grande demais"})
	} else {
		ev.Quantity = n
	}

	// cost_usd
	if n, ok, present := readFloat(raw, "cost_usd"); !present {
		errs = append(errs, FieldError{Field: "cost_usd", Message: "é obrigatório"})
	} else if !ok {
		errs = append(errs, FieldError{Field: "cost_usd", Message: "deve ser um número"})
	} else if n < 0 {
		errs = append(errs, FieldError{Field: "cost_usd", Message: "deve ser maior ou igual a 0"})
	} else if n > 1e9 {
		errs = append(errs, FieldError{Field: "cost_usd", Message: "é grande demais"})
	} else {
		ev.CostUSD = n
	}

	// timestamp
	if s, ok, present := readString(raw, "timestamp"); !present {
		errs = append(errs, FieldError{Field: "timestamp", Message: "é obrigatório"})
	} else if !ok {
		errs = append(errs, FieldError{Field: "timestamp", Message: "deve ser uma string"})
	} else if parsed, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(s)); err != nil {
		errs = append(errs, FieldError{Field: "timestamp", Message: "deve estar no formato ISO-8601 (ex.: 2026-12-15T10:30:00Z)"})
	} else if parsed.After(now) {
		errs = append(errs, FieldError{Field: "timestamp", Message: "não pode estar no futuro"})
	} else {
		ev.Timestamp = parsed.UTC()
	}

	if len(errs) > 0 {
		return Event{}, errs
	}
	return ev, nil
}

func readString(raw map[string]json.RawMessage, key string) (value string, ok bool, present bool) {
	v, exists := raw[key]
	if !exists || bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
		return "", false, false
	}
	if err := json.Unmarshal(v, &value); err != nil {
		return "", false, true
	}
	return value, true, true
}

func readFloat(raw map[string]json.RawMessage, key string) (value float64, ok bool, present bool) {
	v, exists := raw[key]
	if !exists || bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
		return 0, false, false
	}
	if err := json.Unmarshal(v, &value); err != nil {
		return 0, false, true
	}
	return value, true, true
}
