package adapters

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func sampleSnapshot() Snapshot {
	return Snapshot{
		Periods: []PeriodView{
			{Period: "2023", Currency: "USD"},
			{Period: "2024", Currency: "USD"},
		},
		Metrics: []MetricView{
			{ID: "current_ratio", Name: "Current ratio", Category: "liquidity", Period: "2023", Currency: "USD", Unit: "ratio", Value: ptr(2), Formula: "current_assets / current_liabilities", Status: "ok"},
			{ID: "current_ratio", Name: "Current ratio", Category: "liquidity", Period: "2024", Currency: "USD", Unit: "ratio", Value: ptr(1.5), Formula: "current_assets / current_liabilities", Status: "ok"},
			{ID: "roe", Name: "Return on equity", Category: "profitability", Period: "2024", Currency: "USD", Unit: "percent", Value: nil, Formula: "net_income / total_equity", Status: "missing", Reason: "zero_denominator"},
		},
	}
}

func ptr(v float64) *float64 { return &v }

func TestReadSnapshotFiltersByPeriodAndMetric(t *testing.T) {
	snapshot := sampleSnapshot()
	all, err := ReadSnapshot(snapshot, ReadRequest{})
	if err != nil {
		t.Fatalf("read all: %v", err)
	}
	if len(all.Periods) != 2 || len(all.Metrics) != 3 {
		t.Fatalf("expected full snapshot, got %d periods and %d metrics", len(all.Periods), len(all.Metrics))
	}
	byPeriod, err := ReadSnapshot(snapshot, ReadRequest{Period: "2024"})
	if err != nil {
		t.Fatalf("read period: %v", err)
	}
	if len(byPeriod.Periods) != 1 || byPeriod.Periods[0].Period != "2024" {
		t.Fatalf("unexpected period filter: %+v", byPeriod.Periods)
	}
	if len(byPeriod.Metrics) != 2 {
		t.Fatalf("expected 2 metrics for 2024, got %d", len(byPeriod.Metrics))
	}
	byMetric, err := ReadSnapshot(snapshot, ReadRequest{Period: "2024", Metric: "current_ratio"})
	if err != nil {
		t.Fatalf("read metric: %v", err)
	}
	if len(byMetric.Metrics) != 1 || byMetric.Metrics[0].ID != "current_ratio" {
		t.Fatalf("unexpected metric filter: %+v", byMetric.Metrics)
	}
	if byMetric.Metrics[0].Value == nil || *byMetric.Metrics[0].Value != 1.5 {
		t.Fatalf("unexpected metric value: %+v", byMetric.Metrics[0])
	}
}

func TestReadSnapshotRejectsUnknownSelectors(t *testing.T) {
	snapshot := sampleSnapshot()
	if _, err := ReadSnapshot(snapshot, ReadRequest{Period: "2030"}); err == nil || !strings.Contains(err.Error(), "unknown period") {
		t.Fatalf("expected unknown period error, got %v", err)
	}
	if _, err := ReadSnapshot(snapshot, ReadRequest{Metric: "ebitda_margin"}); err == nil || !strings.Contains(err.Error(), "unknown metric") {
		t.Fatalf("expected unknown metric error, got %v", err)
	}
}

func TestReadSnapshotIsReadOnlyAndIndependent(t *testing.T) {
	snapshot := sampleSnapshot()
	original := snapshot
	first, err := ReadSnapshot(snapshot, ReadRequest{})
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	*first.Metrics[0].Value = 999
	first.Periods[0].Currency = "XXX"
	first.Metrics = append(first.Metrics, MetricView{ID: "injected"})
	second, err := ReadSnapshot(snapshot, ReadRequest{})
	if err != nil {
		t.Fatalf("read again: %v", err)
	}
	if *second.Metrics[0].Value != 2 || second.Periods[0].Currency != "USD" || len(second.Metrics) != 3 {
		t.Fatalf("snapshot was mutated through a read result: %+v", second)
	}
	if !reflect.DeepEqual(snapshot, original) {
		t.Fatalf("snapshot changed across reads: %+v", snapshot)
	}
}

func TestNewReadOnlyDataToolIsStable(t *testing.T) {
	snapshot := sampleSnapshot()
	dataTool, err := NewReadOnlyDataTool(snapshot)
	if err != nil {
		t.Fatalf("new tool: %v", err)
	}
	if dataTool.Name() != "read_financial_data" {
		t.Fatalf("unexpected tool name %q", dataTool.Name())
	}
	if dataTool.IsLongRunning() {
		t.Fatalf("read-only data tool must not be long running")
	}
	if !strings.Contains(strings.ToLower(dataTool.Description()), "read-only") {
		t.Fatalf("description must say read-only: %q", dataTool.Description())
	}
	first, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	second, err := json.Marshal(sampleSnapshot())
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(first) != string(second) {
		t.Fatalf("snapshot JSON is not deterministic")
	}
}
