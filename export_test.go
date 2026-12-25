package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderJSONIsDeterministicAndComplete(t *testing.T) {
	report := buildReportForFixture(t, "testdata/statements.json")
	first, err := RenderJSON(report)
	if err != nil {
		t.Fatalf("render json: %v", err)
	}
	second, err := RenderJSON(report)
	if err != nil {
		t.Fatalf("render json again: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatalf("JSON rendering is not deterministic")
	}
	var decoded FinancialReport
	if err := json.Unmarshal(first, &decoded); err != nil {
		t.Fatalf("decode rendered JSON: %v", err)
	}
	if len(decoded.Metrics) != 22 || len(decoded.Trends) != 11 || len(decoded.Periods) != 2 {
		t.Fatalf("rendered JSON lost report data: %d metrics, %d trends", len(decoded.Metrics), len(decoded.Trends))
	}
	text := string(first)
	for _, key := range []string{`"metrics": [`, `"trends": [`, `"risks": []`, `"questions": []`, `"sources": [`} {
		if !strings.Contains(text, key) {
			t.Fatalf("rendered JSON missing %q", key)
		}
	}
}

func TestRenderMarkdownMakesEverythingExplicit(t *testing.T) {
	flagged := buildReportForFixture(t, "testdata/missing_items.json")
	approved, err := ApplyReviewApproval(flagged, true, "A. Analyst, CPA")
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	md := RenderMarkdown(approved)
	for _, want := range []string{
		"# Financial analysis report",
		"Periods: 2024",
		"Review required: yes",
		"Reviewed by: A. Analyst, CPA",
		"## Metrics",
		"| Period | Currency | Metric | Category | Value | Unit | Formula | Sources | Status |",
		"| 2024 | USD | Current ratio | liquidity | unavailable (missing_item) | ratio |",
		"src-bs-2024",
		"## Trends",
		"## Risks",
		"Incomplete data",
		"## Questions",
		"## Sources",
		"## Warnings",
		"missing_item",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("markdown missing %q:\n%s", want, md)
		}
	}
	clean := RenderMarkdown(buildReportForFixture(t, "testdata/statements.json"))
	for _, want := range []string{"Review required: no", "No deterministic risks were flagged.", "| 2024 | USD | Current ratio | liquidity | 2 | ratio |"} {
		if !strings.Contains(clean, want) {
			t.Fatalf("clean markdown missing %q:\n%s", want, clean)
		}
	}
}

func TestRenderMarkdownIncludesNarrative(t *testing.T) {
	report := buildReportForFixture(t, "testdata/statements.json")
	merged, err := MergeNarrative(report, narrativeForReport(report))
	if err != nil {
		t.Fatalf("merge narrative: %v", err)
	}
	md := RenderMarkdown(merged)
	for _, want := range []string{"## Narrative", "Deterministic ratios for 2023 and 2024 in USD.", "current_ratio@2023"} {
		if !strings.Contains(md, want) {
			t.Fatalf("markdown missing narrative content %q:\n%s", want, md)
		}
	}
}

func TestGoldenReports(t *testing.T) {
	report := buildReportForFixture(t, "testdata/statements.json")
	jsonData, err := RenderJSON(report)
	if err != nil {
		t.Fatalf("render json: %v", err)
	}
	markdown := []byte(RenderMarkdown(report))
	files := []struct {
		path string
		data []byte
	}{
		{filepath.Join("testdata", "golden_report.json"), jsonData},
		{filepath.Join("testdata", "golden_report.md"), markdown},
	}
	for _, f := range files {
		if os.Getenv("UPDATE_GOLDEN") == "1" {
			if err := os.WriteFile(f.path, f.data, 0o644); err != nil {
				t.Fatalf("write golden %s: %v", f.path, err)
			}
			continue
		}
		want, err := os.ReadFile(f.path)
		if err != nil {
			t.Fatalf("read golden %s: %v (run with UPDATE_GOLDEN=1 once)", f.path, err)
		}
		if !bytes.Equal(want, f.data) {
			t.Fatalf("golden %s drifted", f.path)
		}
	}
}

func TestExamplesGolden(t *testing.T) {
	report := buildReportForFixture(t, "examples/statements.json")
	if report.ReviewRequired {
		t.Fatalf("example must be a clean report without review gate: %+v", report.ReviewReasons)
	}
	jsonData, err := RenderJSON(report)
	if err != nil {
		t.Fatalf("render json: %v", err)
	}
	markdown := []byte(RenderMarkdown(report))
	files := []struct {
		path string
		data []byte
	}{
		{filepath.Join("examples", "report.json"), jsonData},
		{filepath.Join("examples", "report.md"), markdown},
	}
	for _, f := range files {
		if os.Getenv("UPDATE_GOLDEN") == "1" {
			if err := os.WriteFile(f.path, f.data, 0o644); err != nil {
				t.Fatalf("write example golden %s: %v", f.path, err)
			}
			continue
		}
		want, err := os.ReadFile(f.path)
		if err != nil {
			t.Fatalf("read example golden %s: %v (run with UPDATE_GOLDEN=1 once)", f.path, err)
		}
		if !bytes.Equal(want, f.data) {
			t.Fatalf("example golden %s drifted", f.path)
		}
	}
}
