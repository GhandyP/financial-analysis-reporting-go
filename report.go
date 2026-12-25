package main

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

var (
	// ErrUnknownMetric is returned when the narrative references a metric key
	// that the deterministic calculator did not produce.
	ErrUnknownMetric = errors.New("narrative references unknown metric")
	// ErrMissingMetricExplanation is returned when a metric has no explanation.
	ErrMissingMetricExplanation = errors.New("narrative omits metric explanation")
	// ErrDuplicateMetricExplanation is returned when a metric is explained twice.
	ErrDuplicateMetricExplanation = errors.New("narrative explains a metric more than once")
	// ErrMissingCategory is returned when a required narrative category is empty.
	ErrMissingCategory = errors.New("narrative omits a required category")
	// ErrProseValueMismatch is returned when narrative prose states a number
	// that is not one of the deterministic computed figures.
	ErrProseValueMismatch = errors.New("narrative restates a value that differs from the deterministic calculator")
	// ErrReviewRequired is returned when a report requiring human review is
	// published without explicit approval.
	ErrReviewRequired = errors.New("report requires qualified human review")
)

var numericTokenPattern = regexp.MustCompile(`-?\d[\d,]*(?:\.\d+)?%?`)

// AssembleReport joins the deterministic calculator output into the report
// contract and evaluates the review gate.
func AssembleReport(normalized NormalizedDocument, metrics []Metric, trends []Trend, risks []Risk, questions []Question, warnings []Warning) FinancialReport {
	periods := make([]string, 0, len(normalized.Periods))
	for _, p := range normalized.Periods {
		periods = append(periods, p.Period)
	}
	report := FinancialReport{
		Periods:   periods,
		Metrics:   append([]Metric{}, metrics...),
		Trends:    append([]Trend{}, trends...),
		Risks:     append([]Risk{}, risks...),
		Questions: append([]Question{}, questions...),
		Sources:   append([]Source{}, normalized.Sources...),
		Warnings:  append([]Warning{}, warnings...),
	}
	report.ReviewRequired, report.ReviewReasons = EvaluateReviewGate(report.Metrics, report.Risks, report.Warnings)
	if report.ReviewReasons == nil {
		report.ReviewReasons = []string{}
	}
	return report
}

// EvaluateReviewGate computes deterministically whether publication requires a
// qualified human reviewer: any missing metric, any restatement, or any
// high-severity risk requires review.
func EvaluateReviewGate(metrics []Metric, risks []Risk, warnings []Warning) (bool, []string) {
	reasons := []string{}
	for _, m := range metrics {
		if m.Status == MetricStatusMissing {
			reasons = append(reasons, fmt.Sprintf("missing metric %s in %s (%s)", m.ID, m.Period, m.Reason))
		}
	}
	for _, w := range warnings {
		if w.Code == WarningRestatement {
			reasons = append(reasons, fmt.Sprintf("restatement of %s", w.Period))
		}
	}
	for _, r := range risks {
		if r.Severity == "high" {
			reasons = append(reasons, fmt.Sprintf("high severity risk %s", r.ID))
		}
	}
	return len(reasons) > 0, reasons
}

// MergeNarrative validates a model narrative against the deterministic report
// and attaches it. Any drift — unknown metric, missing explanation, empty
// category or a number in prose that differs from the computed figure —
// rejects the whole narrative and returns the report unchanged.
func MergeNarrative(report FinancialReport, narrative *Narrative) (FinancialReport, error) {
	if narrative == nil {
		return report, fmt.Errorf("%w: narrative is nil", ErrMissingCategory)
	}
	if strings.TrimSpace(narrative.Summary) == "" {
		return report, fmt.Errorf("%w: summary is empty", ErrMissingCategory)
	}
	if strings.TrimSpace(narrative.Trends) == "" {
		return report, fmt.Errorf("%w: trends is empty", ErrMissingCategory)
	}
	if strings.TrimSpace(narrative.Risks) == "" {
		return report, fmt.Errorf("%w: risks is empty", ErrMissingCategory)
	}
	expected := map[string]Metric{}
	for _, m := range report.Metrics {
		expected[MetricKey(m)] = m
	}
	explained := map[string]bool{}
	metricByKey := map[string]Metric{}
	for _, explanation := range narrative.Metrics {
		key := explanation.MetricID
		if _, ok := expected[key]; !ok {
			return report, fmt.Errorf("%w: %s", ErrUnknownMetric, key)
		}
		if explained[key] {
			return report, fmt.Errorf("%w: %s", ErrDuplicateMetricExplanation, key)
		}
		if strings.TrimSpace(explanation.Explanation) == "" {
			return report, fmt.Errorf("%w: explanation for %s is empty", ErrMissingCategory, key)
		}
		explained[key] = true
		metricByKey[key] = expected[key]
	}
	for _, m := range report.Metrics {
		key := MetricKey(m)
		if !explained[key] {
			return report, fmt.Errorf("%w: %s", ErrMissingMetricExplanation, key)
		}
	}
	allNumbers := computedNumbers(report, "")
	for _, explanation := range narrative.Metrics {
		metric := metricByKey[explanation.MetricID]
		allowed := computedNumbers(report, explanation.MetricID)
		if err := validateProseNumbers(explanation.Explanation, allowed, report.Periods, "explanation for "+explanation.MetricID); err != nil {
			return report, err
		}
		_ = metric
	}
	for _, section := range []struct {
		name string
		text string
	}{
		{"summary", narrative.Summary},
		{"trends", narrative.Trends},
		{"risks", narrative.Risks},
	} {
		if err := validateProseNumbers(section.text, allNumbers, report.Periods, section.name); err != nil {
			return report, err
		}
	}
	merged := report
	copied := *narrative
	copied.Metrics = append([]MetricExplanation{}, narrative.Metrics...)
	merged.Narrative = &copied
	return merged, nil
}

// computedNumbers collects the deterministic figures a section may cite. With
// an empty metricKey it returns every computed number in the report.
func computedNumbers(report FinancialReport, metricKey string) []float64 {
	numbers := []float64{}
	add := func(v *float64) {
		if v != nil {
			numbers = append(numbers, *v)
		}
	}
	for _, m := range report.Metrics {
		if metricKey == "" || MetricKey(m) == metricKey {
			add(m.Value)
		}
	}
	for _, t := range report.Trends {
		if metricKey == "" || t.MetricID+"@"+t.ToPeriod == metricKey || t.MetricID+"@"+t.FromPeriod == metricKey {
			add(t.FromValue)
			add(t.ToValue)
			add(t.Change)
			add(t.ChangePct)
		}
	}
	return numbers
}

func validateProseNumbers(text string, allowed []float64, periods []string, context string) error {
	masked := text
	for _, period := range periods {
		masked = strings.ReplaceAll(masked, period, " ")
	}
	for _, quarter := range []string{"Q1", "Q2", "Q3", "Q4"} {
		masked = strings.ReplaceAll(masked, quarter, " ")
	}
	for _, token := range numericTokenPattern.FindAllString(masked, -1) {
		raw := strings.ReplaceAll(strings.TrimSuffix(token, "%"), ",", "")
		value, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			continue
		}
		matched := false
		for _, candidate := range allowed {
			if math.Abs(value-candidate) <= 1e-9 {
				matched = true
				break
			}
		}
		if !matched {
			return fmt.Errorf("%w: %q in %s is not a computed value", ErrProseValueMismatch, token, context)
		}
	}
	return nil
}

// ApplyReviewApproval enforces the human review gate. A report that requires
// review is only released with approved=true and a non-empty reviewer
// identity, which is recorded on the report.
func ApplyReviewApproval(report FinancialReport, approved bool, reviewer string) (FinancialReport, error) {
	trimmedReviewer := strings.TrimSpace(reviewer)
	if report.ReviewRequired && !approved {
		return report, fmt.Errorf("%w: %s (rerun with -approve and -reviewer after review)",
			ErrReviewRequired, strings.Join(report.ReviewReasons, "; "))
	}
	if approved {
		if trimmedReviewer == "" {
			return report, errors.New("-reviewer is required with -approve: name the qualified human reviewer")
		}
		report.ReviewedBy = trimmedReviewer
	}
	return report, nil
}

func formatNumber(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}
