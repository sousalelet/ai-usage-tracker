package domain

import (
	"math"
	"time"
)

const microsScale = 1_000_000

func toMicros(v float64) int64 {
	return int64(math.Round(v * microsScale))
}

func fromMicros(m int64) float64 {
	return float64(m) / microsScale
}

func BuildSummary(developerID, month string, events []Event) Summary {
	type acc struct {
		quantityMicros int64
		costMicros     int64
		events         int
	}

	totals := make(map[string]*acc)
	for tool := range ValidTools {
		totals[tool] = &acc{}
	}

	var totalCostMicros int64
	var lastActivity time.Time

	for _, ev := range events {
		costM := toMicros(ev.CostUSD)
		qtyM := toMicros(ev.Quantity)
		totalCostMicros += costM

		a, exists := totals[ev.Tool]
		if !exists {
			a = &acc{}
			totals[ev.Tool] = a
		}
		a.quantityMicros += qtyM
		a.costMicros += costM
		a.events++

		ts := ev.Timestamp.UTC()
		if lastActivity.IsZero() || ts.After(lastActivity) {
			lastActivity = ts
		}
	}

	byTool := make(map[string]ToolSummary, len(totals))
	for tool, a := range totals {
		byTool[tool] = ToolSummary{
			Quantity: fromMicros(a.quantityMicros),
			CostUSD:  fromMicros(a.costMicros),
			Events:   a.events,
		}
	}

	lastStr := ""
	if !lastActivity.IsZero() {
		lastStr = lastActivity.Format(time.RFC3339)
	}

	return Summary{
		DeveloperID:  developerID,
		Month:        month,
		TotalCostUSD: fromMicros(totalCostMicros),
		TotalEvents:  len(events),
		ByTool:       byTool,
		LastActivity: lastStr,
	}
}
