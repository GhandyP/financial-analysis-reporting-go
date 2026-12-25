package main

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func mustCalculateFixture(t *testing.T) ([]Metric, []Warning) {
	t.Helper()
	doc, err := LoadDocument("testdata/statements.json")
	if err != nil {
		t.Fatalf("load fixture: %v", err)
	}
	normalized, err := Normalize(doc)
	if err != nil {
		t.Fatalf("normalize fixture: %v", err)
	}
	return Calculate(normalized)
}

func findMetric(t *testing.T, metrics []Metric, id, period string) Metric {
	t.Helper()
	for _, m := range metrics {
		if m.ID == id && m.Period == period {
			return m
		}
	}
	t.Fatalf("metric %s for %s not found", id, period)
	return Metric{}
}

func TestCalculateRatiosForFixture(t *testing.T) {
	metrics, warnings := mustCalculateFixture(t)
	if len(metrics) != 22 {
		t.Fatalf("expected 11 ratios for each of 2 periods (22), got %d", len(metrics))
	}
	if len(warnings) != 0 {
		t.Fatalf("expected no warnings for the clean fixture, got %+v", warnings)
	}
	type expectation struct {
		id     string
		period string
		value  float64
		unit   string
	}
	cases := []expectation{
		{"current_ratio", "2024", 2, "ratio"},
		{"quick_ratio", "2024", 1.6, "ratio"},
		{"cash_ratio", "2024", 0.6667, "ratio"},
		{"debt_to_equity", "2024", 0.4941, "ratio"},
		{"debt_to_assets", "2024", 0.3, "ratio"},
		{"gross_margin", "2024", 41.67, "percent"},
		{"operating_margin", "2024", 21.67, "percent"},
		{"net_margin", "2024", 14.17, "percent"},
		{"roa", "2024", 12.14, "percent"},
		{"roe", "2024", 20, "percent"},
		{"asset_turnover", "2024", 0.8571, "ratio"},
		{"current_ratio", "2023", 2, "ratio"},
		{"debt_to_equity", "2023", 0.5714, "ratio"},
		{"debt_to_assets", "2023", 0.3333, "ratio"},
		{"gross_margin", "2023", 40, "percent"},
		{"operating_margin", "2023", 20, "percent"},
		{"net_margin", "2023", 12, "percent"},
		{"roa", "2023", 10, "percent"},
		{"roe", "2023", 17.14, "percent"},
		{"asset_turnover", "2023", 0.8333, "ratio"},
	}
	for _, tc := range cases {
		m := findMetric(t, metrics, tc.id, tc.period)
		if m.Status != MetricStatusOK || m.Value == nil {
			t.Fatalf("%s %s: expected ok metric, got status=%q reason=%q", tc.id, tc.period, m.Status, m.Reason)
		}
		if math.Abs(*m.Value-tc.value) > 1e-9 {
			t.Fatalf("%s %s: expected value %v, got %v", tc.id, tc.period, tc.value, *m.Value)
		}
		if m.Unit != tc.unit {
			t.Fatalf("%s %s: expected unit %q, got %q", tc.id, tc.period, tc.unit, m.Unit)
		}
	}
}

func TestEveryMetricCarriesPeriodCurrencyAndSources(t *testing.T) {
	metrics, _ := mustCalculateFixture(t)
	for _, m := range metrics {
		if m.Period == "" || m.Currency != "USD" || len(m.Sources) == 0 {
			t.Fatalf("metric missing provenance: %+v", m)
		}
		if m.Formula == "" || len(m.Inputs) == 0 {
			t.Fatalf("metric missing formula or inputs: %+v", m)
		}
		if m.Status == MetricStatusOK && m.Value == nil {
			t.Fatalf("ok metric without value: %+v", m)
		}
	}
	roa := findMetric(t, metrics, "roa", "2024")
	if len(roa.Sources) != 2 || roa.Sources[0] != "src-is-2024" || roa.Sources[1] != "src-bs-2024" {
		t.Fatalf("expected roa sources from income then balance sheet, got %+v", roa.Sources)
	}
}

func TestCalculateZeroDenominatorIsMissingNotNaN(t *testing.T) {
	p := periodDoc("2024", "USD", 0, 100)
	p.Statements[0].Items = []StatementLine{
		{Item: ItemCurrentAssets, Value: 100},
		{Item: ItemInventory, Value: 10},
		{Item: ItemCashAndEquivalents, Value: 20},
		{Item: ItemCurrentLiabilities, Value: 0},
		{Item: ItemTotalAssets, Value: 0},
		{Item: ItemTotalEquity, Value: 0},
		{Item: ItemTotalDebt, Value: 50},
	}
	p.Statements[1].Items = []StatementLine{
		{Item: ItemRevenue, Value: 0},
		{Item: ItemCostOfGoodsSold, Value: 5},
		{Item: ItemOperatingIncome, Value: 1},
		{Item: ItemNetIncome, Value: 10},
	}
	normalized, err := Normalize(StatementDocument{Periods: []FinancialPeriod{p}})
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	metrics, warnings := Calculate(normalized)
	for _, id := range []string{"current_ratio", "quick_ratio", "cash_ratio", "debt_to_equity", "debt_to_assets", "roe", "asset_turnover", "gross_margin"} {
		m := findMetric(t, metrics, id, "2024")
		if m.Status != MetricStatusMissing || m.Value != nil {
			t.Fatalf("%s: expected missing metric with nil value, got %+v", id, m)
		}
		if m.Reason != "zero_denominator" {
			t.Fatalf("%s: expected reason zero_denominator, got %q", id, m.Reason)
		}
	}
	zeroWarnings := 0
	for _, w := range warnings {
		if w.Code == WarningZeroDenominator {
			zeroWarnings++
		}
	}
	if zeroWarnings == 0 {
		t.Fatalf("expected zero_denominator warnings, got %+v", warnings)
	}
	data, err := json.Marshal(metrics)
	if err != nil {
		t.Fatalf("marshal metrics: %v", err)
	}
	if strings.Contains(string(data), "NaN") || strings.Contains(string(data), "Inf") {
		t.Fatalf("metrics JSON contains non-finite value: %s", data)
	}
}

func TestCalculateMissingItemIsExplicit(t *testing.T) {
	p := periodDoc("2024", "USD", 150, 100)
	p.Statements[0].Items = []StatementLine{{Item: ItemCurrentAssets, Value: 100}}
	p.Statements[1].Items = []StatementLine{{Item: ItemRevenue, Value: 150}}
	normalized, err := Normalize(StatementDocument{Periods: []FinancialPeriod{p}})
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	metrics, warnings := Calculate(normalized)
	m := findMetric(t, metrics, "current_ratio", "2024")
	if m.Status != MetricStatusMissing || m.Reason != "missing_item" || m.Value != nil {
		t.Fatalf("expected missing_item metric, got %+v", m)
	}
	if len(m.Inputs) != 2 || m.Inputs[0] != ItemCurrentAssets || m.Inputs[1] != ItemCurrentLiabilities {
		t.Fatalf("missing metric must still name its inputs, got %+v", m.Inputs)
	}
	found := false
	for _, w := range warnings {
		if w.Code == WarningMissingItem && strings.Contains(w.Message, ItemCurrentLiabilities) {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing_item warning naming current_liabilities, got %+v", warnings)
	}
}
