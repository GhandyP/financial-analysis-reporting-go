package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testDeps() dependencies {
	return dependencies{
		getenv: func(string) string { return "" },
		explain: func(context.Context, NarratorConfig) (*Narrative, error) {
			return nil, errUnexpectedExplainCall
		},
	}
}

var errUnexpectedExplainCall = &unexpectedExplainError{}

type unexpectedExplainError struct{}

func (e *unexpectedExplainError) Error() string {
	return "explain must not be called when -no-narrative is set"
}

func executeCLI(t *testing.T, deps dependencies, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(context.Background(), args, strings.NewReader(stdin), &stdout, &stderr, deps)
	return code, stdout.String(), stderr.String()
}

func TestCLIDeterministicJSONFromFile(t *testing.T) {
	code, stdout, stderr := executeCLI(t, testDeps(), "", "-input", "testdata/statements.json", "-no-narrative")
	if code != 0 {
		t.Fatalf("expected exit 0, got %d stderr=%s", code, stderr)
	}
	if stderr != "" {
		t.Fatalf("expected empty stderr, got %q", stderr)
	}
	var decoded FinancialReport
	if err := json.Unmarshal([]byte(stdout), &decoded); err != nil {
		t.Fatalf("stdout is not report JSON: %v\n%s", err, stdout)
	}
	if len(decoded.Metrics) != 22 || decoded.ReviewRequired {
		t.Fatalf("unexpected report: %d metrics reviewRequired=%v", len(decoded.Metrics), decoded.ReviewRequired)
	}
}

func TestCLIDeterministicMarkdownToFile(t *testing.T) {
	dir := t.TempDir()
	outPath := filepath.Join(dir, "report.md")
	code, stdout, stderr := executeCLI(t, testDeps(), "",
		"-input", "testdata/statements.json", "-no-narrative", "-format", "markdown", "-export", outPath)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d stderr=%s", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("exported report must not be printed to stdout: %q", stdout)
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read exported file: %v", err)
	}
	if !strings.Contains(string(data), "# Financial analysis report") {
		t.Fatalf("unexpected export content: %s", data)
	}
}

func TestCLIReadsStdin(t *testing.T) {
	input, err := os.ReadFile("testdata/statements.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	code, stdout, stderr := executeCLI(t, testDeps(), string(input), "-no-narrative")
	if code != 0 {
		t.Fatalf("expected exit 0, got %d stderr=%s", code, stderr)
	}
	if !strings.Contains(stdout, `"reviewRequired": false`) {
		t.Fatalf("stdin path did not produce the expected report: %s", stdout)
	}
}

func TestCLIReviewGateBlocksUnapprovedPublication(t *testing.T) {
	dir := t.TempDir()
	outPath := filepath.Join(dir, "blocked.json")
	code, stdout, stderr := executeCLI(t, testDeps(), "",
		"-input", "testdata/missing_items.json", "-no-narrative", "-export", outPath)
	if code != 3 {
		t.Fatalf("expected exit 3 for review-required report, got %d stderr=%s", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("blocked report must not be published to stdout: %q", stdout)
	}
	if !strings.Contains(stderr, "requires qualified human review") ||
		!strings.Contains(stderr, "missing metric current_ratio in 2024 (missing_item)") {
		t.Fatalf("stderr must name the review requirement and reason: %q", stderr)
	}
	if _, err := os.Stat(outPath); !os.IsNotExist(err) {
		t.Fatalf("blocked export file must not be created")
	}
}

func TestCLIApprovedReportIsWritten(t *testing.T) {
	dir := t.TempDir()
	outPath := filepath.Join(dir, "approved.json")
	code, stdout, stderr := executeCLI(t, testDeps(), "",
		"-input", "testdata/missing_items.json", "-no-narrative", "-export", outPath,
		"-approve", "-reviewer", "A. Analyst, CPA")
	if code != 0 {
		t.Fatalf("expected exit 0, got %d stderr=%s", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("unexpected stdout: %q", stdout)
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read approved export: %v", err)
	}
	if !strings.Contains(string(data), `"reviewedBy": "A. Analyst, CPA"`) {
		t.Fatalf("approved export missing reviewer: %s", data)
	}
}

func TestCLIUsageErrors(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"unknown flag", []string{"-bogus"}},
		{"invalid format", []string{"-input", "testdata/statements.json", "-no-narrative", "-format", "xml"}},
		{"positional argument", []string{"testdata/statements.json"}},
		{"approve without reviewer", []string{"-input", "testdata/statements.json", "-no-narrative", "-approve"}},
		{"reviewer without approve", []string{"-input", "testdata/statements.json", "-no-narrative", "-reviewer", "X"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, _, stderr := executeCLI(t, testDeps(), "", tc.args...)
			if code != 2 {
				t.Fatalf("expected exit 2, got %d stderr=%s", code, stderr)
			}
			if strings.TrimSpace(stderr) == "" {
				t.Fatalf("usage error must explain itself on stderr")
			}
		})
	}
}

func TestCLIInputErrors(t *testing.T) {
	cases := []struct {
		name  string
		stdin string
		args  []string
		want  string
	}{
		{"missing file", "", []string{"-input", "testdata/nope.json", "-no-narrative"}, "open input"},
		{"malformed json", `{"periods": [`, []string{"-no-narrative"}, "decode statement document"},
		{"unknown field", `{"periods": [], "x": 1}`, []string{"-no-narrative"}, "unknown field"},
		{"invalid document", `{"periods": []}`, []string{"-no-narrative"}, "at least one period"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, stderr := executeCLI(t, testDeps(), tc.stdin, tc.args...)
			if code != 1 {
				t.Fatalf("expected exit 1, got %d stderr=%s", code, stderr)
			}
			if stdout != "" {
				t.Fatalf("input error must not emit a report: %q", stdout)
			}
			if !strings.Contains(stderr, tc.want) {
				t.Fatalf("stderr %q does not contain %q", stderr, tc.want)
			}
		})
	}
}

func TestCLIModelPathRequiresKey(t *testing.T) {
	code, stdout, stderr := executeCLI(t, testDeps(), "", "-input", "testdata/statements.json")
	if code != 1 {
		t.Fatalf("expected exit 1 without credentials, got %d", code)
	}
	if stdout != "" {
		t.Fatalf("missing credential must not emit a report: %q", stdout)
	}
	if !strings.Contains(stderr, "GOOGLE_API_KEY") || !strings.Contains(stderr, "-no-narrative") {
		t.Fatalf("stderr must name GOOGLE_API_KEY and -no-narrative: %q", stderr)
	}
}

func TestCLIModelPathWithInjectedNarrative(t *testing.T) {
	report := buildReportForFixture(t, "testdata/statements.json")
	narrative := narrativeForReport(report)
	captured := NarratorConfig{}
	deps := dependencies{
		getenv: func(key string) string {
			switch key {
			case "GOOGLE_API_KEY":
				return "test-key"
			case "ADK_MODEL":
				return "gemini-test-model"
			}
			return ""
		},
		explain: func(_ context.Context, cfg NarratorConfig) (*Narrative, error) {
			captured = cfg
			return narrative, nil
		},
	}
	code, stdout, stderr := executeCLI(t, deps, "", "-input", "testdata/statements.json")
	if code != 0 {
		t.Fatalf("expected exit 0, got %d stderr=%s", code, stderr)
	}
	if captured.ModelName != "gemini-test-model" || captured.APIKey != "test-key" {
		t.Fatalf("model configuration not passed through: %+v", captured)
	}
	if len(captured.Metrics) != 22 || len(captured.Snapshot.Metrics) != 22 {
		t.Fatalf("snapshot or metrics not built for the narrator")
	}
	if !strings.Contains(stdout, `"narrative": {`) || !strings.Contains(stdout, `"summary": "Deterministic ratios for 2023 and 2024 in USD."`) {
		t.Fatalf("narrative missing from output: %s", stdout)
	}
}

func TestCLIModelDriftIsRejected(t *testing.T) {
	report := buildReportForFixture(t, "testdata/statements.json")
	bad := narrativeForReport(report)
	for i := range bad.Metrics {
		if bad.Metrics[i].MetricID == "net_margin@2024" {
			bad.Metrics[i].Explanation = "Net margin is 99% in 2024."
		}
	}
	deps := dependencies{
		getenv: func(key string) string {
			if key == "GOOGLE_API_KEY" {
				return "test-key"
			}
			return ""
		},
		explain: func(context.Context, NarratorConfig) (*Narrative, error) { return bad, nil },
	}
	code, stdout, stderr := executeCLI(t, deps, "", "-input", "testdata/statements.json")
	if code != 1 {
		t.Fatalf("expected exit 1 on drift, got %d stderr=%s", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("drifted narrative must not publish a report: %q", stdout)
	}
	if !strings.Contains(stderr, "does not differ") && !strings.Contains(stderr, "differs from the deterministic calculator") {
		t.Fatalf("stderr must explain the drift: %q", stderr)
	}
}

func TestCLIHelp(t *testing.T) {
	code, stdout, stderr := executeCLI(t, testDeps(), "", "-h")
	if code != 0 {
		t.Fatalf("expected exit 0 for help, got %d stderr=%s", code, stderr)
	}
	for _, want := range []string{"Usage:", "-input", "-format", "-export", "-no-narrative", "-approve", "-reviewer", "-model", "Exit codes", "0", "3"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("help missing %q:\n%s", want, stdout)
		}
	}
}
