// Package adapters holds read-only boundaries between the deterministic Go
// domain and external consumers such as the Google ADK agent.
package adapters

import (
	"fmt"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/functiontool"
)

// PeriodView is the read-only view of one validated reporting period.
type PeriodView struct {
	Period   string `json:"period"`
	Currency string `json:"currency"`
}

// MetricView is the read-only view of one deterministic metric. Value is nil
// exactly when Status is "missing".
type MetricView struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Category string   `json:"category"`
	Period   string   `json:"period"`
	Currency string   `json:"currency"`
	Unit     string   `json:"unit"`
	Value    *float64 `json:"value"`
	Formula  string   `json:"formula"`
	Status   string   `json:"status"`
	Reason   string   `json:"reason,omitempty"`
}

// Snapshot is the complete read-only data surface exposed to the agent:
// validated periods and deterministic metrics computed in Go.
type Snapshot struct {
	Periods []PeriodView `json:"periods"`
	Metrics []MetricView `json:"metrics"`
}

// ReadRequest selects an optional period and/or metric from the snapshot.
type ReadRequest struct {
	Period string `json:"period,omitempty" jsonschema:"Optional period label to filter, for example 2024."`
	Metric string `json:"metric,omitempty" jsonschema:"Optional metric id to filter, for example current_ratio."`
}

// ReadResult is the filtered read-only slice of the snapshot.
type ReadResult struct {
	Periods []PeriodView `json:"periods"`
	Metrics []MetricView `json:"metrics"`
}

// ReadSnapshot returns a filtered, independent copy of the snapshot. Unknown
// selectors are rejected instead of silently returning empty data.
func ReadSnapshot(snapshot Snapshot, req ReadRequest) (ReadResult, error) {
	if req.Period != "" {
		known := false
		for _, p := range snapshot.Periods {
			if p.Period == req.Period {
				known = true
				break
			}
		}
		if !known {
			return ReadResult{}, fmt.Errorf("unknown period %q", req.Period)
		}
	}
	if req.Metric != "" {
		known := false
		for _, m := range snapshot.Metrics {
			if m.ID == req.Metric {
				known = true
				break
			}
		}
		if !known {
			return ReadResult{}, fmt.Errorf("unknown metric %q", req.Metric)
		}
	}
	result := ReadResult{
		Periods: []PeriodView{},
		Metrics: []MetricView{},
	}
	for _, p := range snapshot.Periods {
		if req.Period != "" && p.Period != req.Period {
			continue
		}
		result.Periods = append(result.Periods, p)
	}
	for _, m := range snapshot.Metrics {
		if req.Period != "" && m.Period != req.Period {
			continue
		}
		if req.Metric != "" && m.ID != req.Metric {
			continue
		}
		metric := m
		if m.Value != nil {
			value := *m.Value
			metric.Value = &value
		}
		result.Metrics = append(result.Metrics, metric)
	}
	return result, nil
}

// NewReadOnlyDataTool builds the ADK function tool over a private copy of the
// snapshot. The tool has no write path and no network access: its only effect
// is returning filtered copies of already computed data.
func NewReadOnlyDataTool(snapshot Snapshot) (tool.Tool, error) {
	private := cloneSnapshot(snapshot)
	return functiontool.New(functiontool.Config{
		Name:        "read_financial_data",
		Description: "Read-only access to the validated financial periods and the deterministic ratio metrics computed in Go. Use it to read figures before writing the narrative; it never modifies any value.",
	}, func(_ agent.Context, req ReadRequest) (ReadResult, error) {
		return ReadSnapshot(private, req)
	})
}

func cloneSnapshot(snapshot Snapshot) Snapshot {
	cloned := Snapshot{
		Periods: append([]PeriodView{}, snapshot.Periods...),
		Metrics: make([]MetricView, 0, len(snapshot.Metrics)),
	}
	for _, m := range snapshot.Metrics {
		metric := m
		if m.Value != nil {
			value := *m.Value
			metric.Value = &value
		}
		cloned.Metrics = append(cloned.Metrics, metric)
	}
	return cloned
}
