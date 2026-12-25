package main

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func buildReportForFixture(t *testing.T, path string) FinancialReport {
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
	return AssembleReport(normalized, metrics, trends, risks, questions, allWarnings)
}

func TestAssembleReportCleanFixtureNotReviewRequired(t *testing.T) {
	report := buildReportForFixture(t, "testdata/statements.json")
	if !reflect.DeepEqual(report.Periods, []string{"2023", "2024"}) {
		t.Fatalf("unexpected periods: %+v", report.Periods)
	}
	if len(report.Metrics) != 22 || len(report.Trends) != 11 {
		t.Fatalf("unexpected metric/trend counts: %d/%d", len(report.Metrics), len(report.Trends))
	}
	if len(report.Risks) != 0 || len(report.Questions) != 0 || len(report.Warnings) != 0 {
		t.Fatalf("clean fixture should have no findings: risks=%d questions=%d warnings=%d",
			len(report.Risks), len(report.Questions), len(report.Warnings))
	}
	if len(report.Sources) != 4 {
		t.Fatalf("expected 4 sources, got %d: %+v", len(report.Sources), report.Sources)
	}
	if report.ReviewRequired {
		t.Fatalf("clean fixture must not require review: %+v", report.ReviewReasons)
	}
	if report.ReviewReasons == nil || len(report.ReviewReasons) != 0 {
		t.Fatalf("reviewReasons must be an empty non-nil array, got %#v", report.ReviewReasons)
	}
	if report.Narrative != nil {
		t.Fatalf("deterministic report must not carry a narrative yet")
	}
}

func TestReviewGateFlagsMissingMetricsRestatementAndHighRisk(t *testing.T) {
	cases := []struct {
		name     string
		path     string
		wantPart string
	}{
		{"zero denominators", "testdata/zero_denominator.json", "missing metric current_ratio in 2024 (zero_denominator)"},
		{"zero denominators high risk", "testdata/zero_denominator.json", "high severity risk negative_profitability:2024:gross_margin"},
		{"restatement", "testdata/restatement.json", "restatement of 2024"},
		{"missing items", "testdata/missing_items.json", "missing metric current_ratio in 2024 (missing_item)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			report := buildReportForFixture(t, tc.path)
			if !report.ReviewRequired {
				t.Fatalf("expected reviewRequired=true for %s", tc.path)
			}
			found := false
			for _, reason := range report.ReviewReasons {
				if strings.Contains(reason, tc.wantPart) {
					found = true
				}
			}
			if !found {
				t.Fatalf("expected review reason containing %q, got %+v", tc.wantPart, report.ReviewReasons)
			}
		})
	}
}

func narrativeForReport(report FinancialReport) *Narrative {
	narrative := &Narrative{
		Summary: "Deterministic ratios for 2023 and 2024 in USD.",
		Trends:  "Trends follow the deterministic calculator.",
		Risks:   "No deterministic risks were flagged.",
	}
	for _, m := range report.Metrics {
		explanation := m.Name + " for " + m.Period + " in " + m.Currency + "."
		if m.Value != nil {
			if m.Unit == "percent" {
				explanation += " Reported value: " + formatNumber(*m.Value) + "%."
			} else {
				explanation += " Reported value: " + formatNumber(*m.Value) + "."
			}
		} else {
			explanation += " Value unavailable."
		}
		narrative.Metrics = append(narrative.Metrics, MetricExplanation{
			MetricID:    MetricKey(m),
			Explanation: explanation,
		})
	}
	return narrative
}

func TestMergeNarrativeAcceptsValidNarrativeAndKeepsValues(t *testing.T) {
	report := buildReportForFixture(t, "testdata/statements.json")
	before := append([]Metric{}, report.Metrics...)
	merged, err := MergeNarrative(report, narrativeForReport(report))
	if err != nil {
		t.Fatalf("merge valid narrative: %v", err)
	}
	if merged.Narrative == nil || merged.Narrative.Summary == "" {
		t.Fatalf("narrative not attached")
	}
	if !reflect.DeepEqual(before, merged.Metrics) {
		t.Fatalf("narrative merge changed metric values")
	}
	if report.Narrative != nil {
		t.Fatalf("original report must not be mutated")
	}
}

func TestMergeNarrativeRejectsDrift(t *testing.T) {
	report := buildReportForFixture(t, "testdata/statements.json")
	base := func() *Narrative { return narrativeForReport(report) }

	cases := []struct {
		name   string
		mutate func(n *Narrative)
		want   error
		text   string
	}{
		{"unknown metric", func(n *Narrative) {
			n.Metrics = append(n.Metrics, MetricExplanation{MetricID: "ebitda_margin@2024", Explanation: "Unknown."})
		}, ErrUnknownMetric, "ebitda_margin@2024"},
		{"missing explanation", func(n *Narrative) {
			n.Metrics = n.Metrics[1:]
		}, ErrMissingMetricExplanation, "current_ratio@2023"},
		{"duplicate explanation", func(n *Narrative) {
			n.Metrics = append(n.Metrics, n.Metrics[0])
		}, ErrDuplicateMetricExplanation, "current_ratio@2023"},
		{"empty summary", func(n *Narrative) {
			n.Summary = "   "
		}, ErrMissingCategory, "summary"},
		{"empty trends", func(n *Narrative) {
			n.Trends = ""
		}, ErrMissingCategory, "trends"},
		{"empty risks", func(n *Narrative) {
			n.Risks = ""
		}, ErrMissingCategory, "risks"},
		{"empty explanation", func(n *Narrative) {
			n.Metrics[0].Explanation = "  "
		}, ErrMissingCategory, "explanation"},
		{"prose restates a value", func(n *Narrative) {
			for i := range n.Metrics {
				if n.Metrics[i].MetricID == "net_margin@2024" {
					n.Metrics[i].Explanation = "Net margin is 99.00% in 2024."
				}
			}
		}, ErrProseValueMismatch, "99"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			narrative := base()
			tc.mutate(narrative)
			merged, err := MergeNarrative(report, narrative)
			if err == nil {
				t.Fatalf("expected error %v, got nil", tc.want)
			}
			if !errors.Is(err, tc.want) {
				t.Fatalf("expected error wrapping %v, got %v", tc.want, err)
			}
			if !strings.Contains(err.Error(), tc.text) {
				t.Fatalf("error %q does not name %q", err.Error(), tc.text)
			}
			if merged.Narrative != nil {
				t.Fatalf("rejected narrative must not be attached")
			}
			if !reflect.DeepEqual(merged.Metrics, report.Metrics) {
				t.Fatalf("rejected narrative must not change metrics")
			}
		})
	}
}

func TestApplyReviewApprovalGate(t *testing.T) {
	flagged := buildReportForFixture(t, "testdata/missing_items.json")
	if _, err := ApplyReviewApproval(flagged, false, ""); !errors.Is(err, ErrReviewRequired) {
		t.Fatalf("expected ErrReviewRequired, got %v", err)
	}
	if _, err := ApplyReviewApproval(flagged, true, "  "); err == nil {
		t.Fatalf("expected reviewer identity requirement")
	}
	approved, err := ApplyReviewApproval(flagged, true, "A. Analyst, CPA")
	if err != nil {
		t.Fatalf("approve flagged report: %v", err)
	}
	if approved.ReviewedBy != "A. Analyst, CPA" {
		t.Fatalf("reviewer not recorded: %q", approved.ReviewedBy)
	}
	clean := buildReportForFixture(t, "testdata/statements.json")
	if _, err := ApplyReviewApproval(clean, false, ""); err != nil {
		t.Fatalf("clean report must not require approval: %v", err)
	}
}
