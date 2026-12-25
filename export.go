package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// RenderJSON renders the report as deterministic, indented JSON. Every array
// is present as [] and missing metric values are null with an explicit status.
func RenderJSON(report FinancialReport) ([]byte, error) {
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("render report JSON: %w", err)
	}
	return append(data, '\n'), nil
}

// RenderMarkdown renders the report as a reviewable Markdown document with
// fixed ordering: provenance, metrics, trends, risks, questions, sources,
// warnings, narrative and review gate.
func RenderMarkdown(report FinancialReport) string {
	var b strings.Builder
	b.WriteString("# Financial analysis report\n\n")
	fmt.Fprintf(&b, "- Periods: %s\n", strings.Join(report.Periods, ", "))
	reviewLine := "no"
	if report.ReviewRequired {
		reviewLine = "yes"
	}
	fmt.Fprintf(&b, "- Review required: %s\n", reviewLine)
	if report.ReviewedBy != "" {
		fmt.Fprintf(&b, "- Reviewed by: %s\n", report.ReviewedBy)
	} else {
		b.WriteString("- Reviewed by: not reviewed\n")
	}
	if len(report.ReviewReasons) > 0 {
		b.WriteString("- Review reasons:\n")
		for _, reason := range report.ReviewReasons {
			fmt.Fprintf(&b, "  - %s\n", reason)
		}
	}
	b.WriteString("\n")

	b.WriteString("## Metrics\n\n")
	b.WriteString("| Period | Currency | Metric | Category | Value | Unit | Formula | Sources | Status |\n")
	b.WriteString("| --- | --- | --- | --- | --- | --- | --- | --- | --- |\n")
	for _, m := range report.Metrics {
		value := "unavailable (" + m.Reason + ")"
		if m.Value != nil {
			value = formatMetricValue(m)
		}
		status := m.Status
		if m.Status == MetricStatusMissing && m.Reason != "" {
			status = MetricStatusMissing + " (" + m.Reason + ")"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s | %s | %s | %s |\n",
			m.Period, m.Currency, m.Name, m.Category, value, m.Unit, m.Formula,
			strings.Join(m.Sources, ", "), status)
	}
	b.WriteString("\n")

	b.WriteString("## Trends\n\n")
	if len(report.Trends) == 0 {
		b.WriteString("No trends available.\n\n")
	} else {
		b.WriteString("| Metric | From | To | From value | To value | Change | Change % | Direction |\n")
		b.WriteString("| --- | --- | --- | --- | --- | --- | --- | --- |\n")
		for _, t := range report.Trends {
			fromValue := "unavailable"
			if t.FromValue != nil {
				fromValue = formatNumber(*t.FromValue)
			}
			toValue := "unavailable"
			if t.ToValue != nil {
				toValue = formatNumber(*t.ToValue)
			}
			change := "—"
			if t.Change != nil {
				change = formatSigned(*t.Change)
			}
			changePct := "—"
			if t.ChangePct != nil {
				changePct = formatSigned(*t.ChangePct) + "%"
			}
			direction := t.Direction
			if t.Reason != "" {
				direction = t.Direction + " (" + t.Reason + ")"
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s | %s | %s |\n",
				t.MetricID, t.FromPeriod, t.ToPeriod, fromValue, toValue, change, changePct, direction)
		}
		b.WriteString("\n")
	}

	b.WriteString("## Risks\n\n")
	if len(report.Risks) == 0 {
		b.WriteString("No deterministic risks were flagged.\n\n")
	} else {
		for _, r := range report.Risks {
			fmt.Fprintf(&b, "- **%s — %s** (%s): %s [source: %s]\n", r.Severity, r.Title, r.Period, r.Detail, r.Source)
		}
		b.WriteString("\n")
	}

	b.WriteString("## Questions\n\n")
	if len(report.Questions) == 0 {
		b.WriteString("No follow-up questions were generated.\n\n")
	} else {
		for i, q := range report.Questions {
			fmt.Fprintf(&b, "%d. %s (%s)\n", i+1, q.Text, q.Period)
		}
		b.WriteString("\n")
	}

	b.WriteString("## Sources\n\n")
	if len(report.Sources) == 0 {
		b.WriteString("No sources recorded.\n\n")
	} else {
		for _, source := range report.Sources {
			label := source.Title
			if label == "" {
				label = source.Locator
			}
			line := "- " + source.ID
			if label != "" {
				line += ": " + label
			}
			if source.Locator != "" && source.Locator != label {
				line += " (" + source.Locator + ")"
			}
			b.WriteString(line + "\n")
		}
		b.WriteString("\n")
	}

	b.WriteString("## Warnings\n\n")
	if len(report.Warnings) == 0 {
		b.WriteString("No warnings.\n\n")
	} else {
		for _, w := range report.Warnings {
			if w.Period != "" {
				fmt.Fprintf(&b, "- %s (%s): %s\n", w.Code, w.Period, w.Message)
			} else {
				fmt.Fprintf(&b, "- %s: %s\n", w.Code, w.Message)
			}
		}
		b.WriteString("\n")
	}

	if report.Narrative != nil {
		b.WriteString("## Narrative\n\n")
		b.WriteString(report.Narrative.Summary + "\n\n")
		b.WriteString("### Metric explanations\n\n")
		for _, explanation := range report.Narrative.Metrics {
			fmt.Fprintf(&b, "- `%s`: %s\n", explanation.MetricID, explanation.Explanation)
		}
		b.WriteString("\n### Trends narrative\n\n")
		b.WriteString(report.Narrative.Trends + "\n\n")
		b.WriteString("### Risks narrative\n\n")
		b.WriteString(report.Narrative.Risks + "\n")
	}
	return b.String()
}

func formatMetricValue(m Metric) string {
	if m.Unit == "percent" {
		return formatNumber(*m.Value) + "%"
	}
	return formatNumber(*m.Value)
}

func formatSigned(v float64) string {
	formatted := formatNumber(v)
	if v > 0 {
		return "+" + formatted
	}
	return formatted
}
