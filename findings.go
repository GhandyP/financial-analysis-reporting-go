package main

import (
	"fmt"
)

// Trend directions.
const (
	DirectionUp      = "up"
	DirectionDown    = "down"
	DirectionFlat    = "flat"
	DirectionMissing = "missing"
)

// BuildTrends derives period-over-period changes for every metric ID across
// the periods in which it appears, in first-appearance order. A missing value
// on either side of a pair produces an explicit "missing" trend, never a
// guessed number.
func BuildTrends(metrics []Metric) []Trend {
	trends := []Trend{}
	order := []string{}
	byID := map[string][]Metric{}
	for _, m := range metrics {
		if _, ok := byID[m.ID]; !ok {
			order = append(order, m.ID)
		}
		byID[m.ID] = append(byID[m.ID], m)
	}
	for _, id := range order {
		series := byID[id]
		for i := 1; i < len(series); i++ {
			from, to := series[i-1], series[i]
			trend := Trend{
				MetricID:   id,
				FromPeriod: from.Period,
				ToPeriod:   to.Period,
				FromValue:  copyValue(from.Value),
				ToValue:    copyValue(to.Value),
			}
			if from.Status != MetricStatusOK || to.Status != MetricStatusOK || from.Value == nil || to.Value == nil {
				trend.Direction = DirectionMissing
				trend.Reason = "missing_value"
				trends = append(trends, trend)
				continue
			}
			places := 4
			if from.Unit == "percent" {
				places = 2
			}
			change := roundTo(*to.Value-*from.Value, places)
			trend.Change = &change
			if *from.Value != 0 {
				changePct := roundTo((*to.Value-*from.Value)/(*from.Value)*100, 2)
				trend.ChangePct = &changePct
			}
			switch {
			case change > 0:
				trend.Direction = DirectionUp
			case change < 0:
				trend.Direction = DirectionDown
			default:
				trend.Direction = DirectionFlat
			}
			trends = append(trends, trend)
		}
	}
	return trends
}

func copyValue(v *float64) *float64 {
	if v == nil {
		return nil
	}
	copied := *v
	return &copied
}

// BuildFindings derives deterministic risks and follow-up questions from the
// computed metrics, trends and warnings. No model output is involved.
func BuildFindings(metrics []Metric, trends []Trend, warnings []Warning) ([]Risk, []Question) {
	_ = trends
	risks := []Risk{}
	questions := []Question{}

	type periodCount struct {
		total   int
		missing int
	}
	periodCounts := map[string]*periodCount{}
	periodOrder := []string{}
	for _, m := range metrics {
		count, ok := periodCounts[m.Period]
		if !ok {
			count = &periodCount{}
			periodCounts[m.Period] = count
			periodOrder = append(periodOrder, m.Period)
		}
		count.total++
		if m.Status == MetricStatusMissing {
			count.missing++
		}
		switch {
		case m.ID == "current_ratio" && m.Status == MetricStatusOK && m.Value != nil && *m.Value < 1:
			risks = append(risks, Risk{
				ID:       "liquidity_shortfall:" + m.Period,
				Period:   m.Period,
				Severity: "high",
				Title:    "Liquidity shortfall",
				Detail: fmt.Sprintf("Current ratio is %.4f in %s, below 1.0: current liabilities exceed current assets.",
					*m.Value, m.Period),
				Source: m.ID,
			})
		case m.ID == "debt_to_equity" && m.Status == MetricStatusOK && m.Value != nil && *m.Value > 1:
			risks = append(risks, Risk{
				ID:       "high_leverage:" + m.Period,
				Period:   m.Period,
				Severity: "medium",
				Title:    "High leverage",
				Detail:   fmt.Sprintf("Debt-to-equity is %.4f in %s, above 1.0.", *m.Value, m.Period),
				Source:   m.ID,
			})
		case m.Unit == "percent" && m.Category == "profitability" && m.Status == MetricStatusOK && m.Value != nil && *m.Value < 0:
			risks = append(risks, Risk{
				ID:       "negative_profitability:" + m.Period + ":" + m.ID,
				Period:   m.Period,
				Severity: "high",
				Title:    "Negative profitability",
				Detail:   fmt.Sprintf("%s is %.2f%% in %s, below zero.", m.Name, *m.Value, m.Period),
				Source:   m.ID,
			})
		}
	}
	for _, period := range periodOrder {
		count := periodCounts[period]
		if count.missing > 0 {
			risks = append(risks, Risk{
				ID:       "incomplete_data:" + period,
				Period:   period,
				Severity: "medium",
				Title:    "Incomplete data",
				Detail: fmt.Sprintf("%d of %d metrics are unavailable in %s; missing values are reported explicitly.",
					count.missing, count.total, period),
				Source: "metrics",
			})
		}
	}
	for _, w := range warnings {
		switch w.Code {
		case WarningRestatement:
			risks = append(risks, Risk{
				ID:       "restatement:" + w.Period,
				Period:   w.Period,
				Severity: "medium",
				Title:    "Restated period",
				Detail:   w.Message,
				Source:   "warning:" + WarningRestatement,
			})
		case WarningCurrencyChange:
			risks = append(risks, Risk{
				ID:       "currency_change:" + w.Period,
				Period:   w.Period,
				Severity: "low",
				Title:    "Currency change",
				Detail:   w.Message,
				Source:   "warning:" + WarningCurrencyChange,
			})
		case WarningMissingPeriod:
			risks = append(risks, Risk{
				ID:       "missing_period:" + w.Period,
				Period:   w.Period,
				Severity: "low",
				Title:    "Missing period",
				Detail:   w.Message,
				Source:   "warning:" + WarningMissingPeriod,
			})
		}
	}

	for _, m := range metrics {
		if m.Status != MetricStatusMissing {
			continue
		}
		reason := m.Reason
		if reason == "missing_item" {
			reason = "missing item"
		} else if reason == "zero_denominator" {
			reason = "zero denominator"
		}
		questions = append(questions, Question{
			ID:     "explain_missing:" + m.Period + ":" + m.ID,
			Period: m.Period,
			Text:   fmt.Sprintf("Why is %s unavailable for %s (%s)?", m.Name, m.Period, reason),
			Source: m.ID,
		})
	}
	for _, r := range risks {
		questions = append(questions, Question{
			ID:     "follow_up:" + r.ID,
			Period: r.Period,
			Text:   followUpText(r),
			Source: r.ID,
		})
	}
	return risks, questions
}

func followUpText(risk Risk) string {
	prefix := risk.ID
	if idx := indexByte(prefix, ':'); idx >= 0 {
		prefix = prefix[:idx]
	}
	switch prefix {
	case "liquidity_shortfall":
		return fmt.Sprintf("What actions are planned to bring the current ratio back above 1.0 in %s?", risk.Period)
	case "negative_profitability":
		return fmt.Sprintf("What drives the negative profitability (%s) in %s, and what is management's plan?", risk.Source, risk.Period)
	case "high_leverage":
		return fmt.Sprintf("What is the repayment or refinancing plan for total debt in %s?", risk.Period)
	case "incomplete_data":
		return fmt.Sprintf("Which missing line items are needed to complete the %s analysis?", risk.Period)
	case "restatement":
		return fmt.Sprintf("Which figures changed in the %s restatement, and why?", risk.Period)
	case "currency_change":
		return fmt.Sprintf("What drove the currency change reported in %s, and how should amounts be compared?", risk.Period)
	case "missing_period":
		return fmt.Sprintf("Why is period %s missing from the supplied statements?", risk.Period)
	default:
		return fmt.Sprintf("What explains the %q finding in %s?", risk.Title, risk.Period)
	}
}

func indexByte(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}
