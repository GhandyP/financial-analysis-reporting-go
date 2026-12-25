package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func analyzeFixture(t *testing.T, path string) ([]Metric, []Trend, []Risk, []Question, []Warning) {
	t.Helper()
	doc, err := LoadDocument(path)
	if err != nil {
		t.Fatalf("load %s: %v", path, err)
	}
	normalized, err := Normalize(doc)
	if err != nil {
		t.Fatalf("normalize %s: %v", path, err)
	}
	metrics, calcWarnings := Calculate(normalized)
	allWarnings := append(append([]Warning{}, normalized.Warnings...), calcWarnings...)
	trends := BuildTrends(metrics)
	risks, questions := BuildFindings(metrics, trends, allWarnings)
	return metrics, trends, risks, questions, allWarnings
}

func TestBuildTrendsForFixture(t *testing.T) {
	metrics, trends, _, _, warnings := analyzeFixture(t, "testdata/statements.json")
	if len(metrics) != 22 {
		t.Fatalf("expected 22 metrics, got %d", len(metrics))
	}
	if len(warnings) != 0 {
		t.Fatalf("expected no warnings, got %+v", warnings)
	}
	if len(trends) != 11 {
		t.Fatalf("expected 11 trends across two periods, got %d", len(trends))
	}
	if trends[0].MetricID != "current_ratio" {
		t.Fatalf("expected trend order to follow metric order, got %+v", trends[0])
	}
	if trends[0].Direction != "flat" || trends[0].Change == nil || *trends[0].Change != 0 {
		t.Fatalf("current_ratio 2.0 -> 2.0 must be flat with zero change, got %+v", trends[0])
	}
	var gross Trend
	for _, tr := range trends {
		if tr.MetricID == "gross_margin" {
			gross = tr
		}
	}
	if gross.Direction != "up" || gross.Change == nil || *gross.Change != 1.67 {
		t.Fatalf("gross_margin 40 -> 41.67 expected up +1.67, got %+v", gross)
	}
	if gross.FromPeriod != "2023" || gross.ToPeriod != "2024" {
		t.Fatalf("unexpected trend periods: %+v", gross)
	}
}

func TestTrendDirectionDown(t *testing.T) {
	metrics := []Metric{
		{ID: "net_margin", Name: "Net margin", Unit: "percent", Period: "2023", Status: MetricStatusOK, Value: floatPtr(10)},
		{ID: "net_margin", Name: "Net margin", Unit: "percent", Period: "2024", Status: MetricStatusOK, Value: floatPtr(8)},
	}
	trends := BuildTrends(metrics)
	if len(trends) != 1 || trends[0].Direction != "down" {
		t.Fatalf("expected down trend, got %+v", trends)
	}
	if trends[0].Change == nil || *trends[0].Change != -2 {
		t.Fatalf("expected change -2, got %+v", trends[0].Change)
	}
	if trends[0].ChangePct == nil || *trends[0].ChangePct != -20 {
		t.Fatalf("expected changePct -20, got %+v", trends[0].ChangePct)
	}
}

func TestTrendWithMissingValueIsExplicit(t *testing.T) {
	metrics := []Metric{
		{ID: "roe", Name: "Return on equity", Unit: "percent", Period: "2023", Status: MetricStatusOK, Value: floatPtr(10)},
		{ID: "roe", Name: "Return on equity", Unit: "percent", Period: "2024", Status: MetricStatusMissing, Reason: "zero_denominator"},
	}
	trends := BuildTrends(metrics)
	if len(trends) != 1 {
		t.Fatalf("expected one trend entry, got %d", len(trends))
	}
	if trends[0].Direction != "missing" || trends[0].Reason != "missing_value" || trends[0].Change != nil || trends[0].ChangePct != nil {
		t.Fatalf("expected explicit missing trend, got %+v", trends[0])
	}
}

func TestFindingsForCleanFixtureAreEmpty(t *testing.T) {
	_, _, risks, questions, _ := analyzeFixture(t, "testdata/statements.json")
	if len(risks) != 0 {
		t.Fatalf("clean fixture must have no risks, got %+v", risks)
	}
	if len(questions) != 0 {
		t.Fatalf("clean fixture must have no questions, got %+v", questions)
	}
}

func TestEdgeCaseFixtures(t *testing.T) {
	cases := []struct {
		name        string
		path        string
		wantWarning string
		wantRisk    string
		check       func(t *testing.T, metrics []Metric, trends []Trend, risks []Risk, warnings []Warning)
	}{
		{
			name: "zero denominators", path: "testdata/zero_denominator.json",
			wantWarning: WarningZeroDenominator, wantRisk: "negative_profitability",
			check: func(t *testing.T, metrics []Metric, trends []Trend, risks []Risk, warnings []Warning) {
				for _, id := range []string{"current_ratio", "quick_ratio", "cash_ratio", "debt_to_equity", "roe"} {
					m := findMetric(t, metrics, id, "2024")
					if m.Status != MetricStatusMissing || m.Reason != "zero_denominator" || m.Value != nil {
						t.Fatalf("%s: expected explicit zero_denominator missing metric, got %+v", id, m)
					}
				}
				data, err := json.Marshal(metrics)
				if err != nil {
					t.Fatalf("marshal: %v", err)
				}
				if strings.Contains(string(data), "NaN") || strings.Contains(string(data), "Inf") {
					t.Fatalf("non-finite metric serialized: %s", data)
				}
			},
		},
		{
			name: "restatement", path: "testdata/restatement.json",
			wantWarning: WarningRestatement, wantRisk: "restatement",
			check: func(t *testing.T, metrics []Metric, trends []Trend, risks []Risk, warnings []Warning) {
				m := findMetric(t, metrics, "gross_margin", "2024")
				// Restated revenue 1100 with COGS 700 => 36.36%.
				if m.Value == nil || *m.Value != 36.36 {
					t.Fatalf("expected restated gross margin 36.36, got %+v", m)
				}
			},
		},
		{
			name: "currency change", path: "testdata/currency_change.json",
			wantWarning: WarningCurrencyChange, wantRisk: "currency_change",
			check: func(t *testing.T, metrics []Metric, trends []Trend, risks []Risk, warnings []Warning) {
				prev := findMetric(t, metrics, "current_ratio", "2023")
				curr := findMetric(t, metrics, "current_ratio", "2024")
				if prev.Currency != "USD" || curr.Currency != "EUR" {
					t.Fatalf("expected USD then EUR metrics, got %s then %s", prev.Currency, curr.Currency)
				}
			},
		},
		{
			name: "missing periods", path: "testdata/missing_periods.json",
			wantWarning: WarningMissingPeriod, wantRisk: "missing_period",
			check: func(t *testing.T, metrics []Metric, trends []Trend, risks []Risk, warnings []Warning) {
				if len(trends) != 11 {
					t.Fatalf("expected 11 trends spanning 2023 to 2025, got %d", len(trends))
				}
				if trends[0].FromPeriod != "2023" || trends[0].ToPeriod != "2025" {
					t.Fatalf("unexpected span: %+v", trends[0])
				}
			},
		},
		{
			name: "missing items", path: "testdata/missing_items.json",
			wantWarning: WarningMissingItem, wantRisk: "incomplete_data",
			check: func(t *testing.T, metrics []Metric, trends []Trend, risks []Risk, warnings []Warning) {
				m := findMetric(t, metrics, "current_ratio", "2024")
				if m.Status != MetricStatusMissing || m.Reason != "missing_item" {
					t.Fatalf("expected missing_item metric, got %+v", m)
				}
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			metrics, trends, risks, questions, warnings := analyzeFixture(t, tc.path)
			if len(metrics) == 0 {
				t.Fatalf("no metrics produced")
			}
			foundWarning := false
			for _, w := range warnings {
				if w.Code == tc.wantWarning {
					foundWarning = true
				}
			}
			if !foundWarning {
				t.Fatalf("expected warning %q, got %+v", tc.wantWarning, warnings)
			}
			foundRisk := false
			for _, r := range risks {
				if strings.HasPrefix(r.ID, tc.wantRisk) {
					foundRisk = true
				}
			}
			if !foundRisk {
				t.Fatalf("expected risk prefix %q, got %+v", tc.wantRisk, risks)
			}
			if len(questions) == 0 {
				t.Fatalf("expected follow-up questions for flagged conditions")
			}
			tc.check(t, metrics, trends, risks, warnings)
			for _, r := range risks {
				if r.ID == "" || r.Period == "" || r.Severity == "" || r.Title == "" || r.Detail == "" || r.Source == "" {
					t.Fatalf("risk missing fields: %+v", r)
				}
			}
			for _, q := range questions {
				if q.ID == "" || q.Period == "" || q.Text == "" || q.Source == "" {
					t.Fatalf("question missing fields: %+v", q)
				}
			}
		})
	}
}

func TestFindingsAreDeterministic(t *testing.T) {
	m1, t1, r1, q1, w1 := analyzeFixture(t, "testdata/zero_denominator.json")
	m2, t2, r2, q2, w2 := analyzeFixture(t, "testdata/zero_denominator.json")
	if !reflect.DeepEqual(m1, m2) || !reflect.DeepEqual(t1, t2) || !reflect.DeepEqual(r1, r2) || !reflect.DeepEqual(q1, q2) || !reflect.DeepEqual(w1, w2) {
		t.Fatalf("pipeline output is not deterministic")
	}
}

func floatPtr(v float64) *float64 { return &v }
