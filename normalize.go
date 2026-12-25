package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Warning codes emitted by the normalizer and the calculator.
const (
	WarningRestatement     = "restatement"
	WarningCurrencyChange  = "currency_change"
	WarningMissingPeriod   = "missing_period"
	WarningZeroDenominator = "zero_denominator"
	WarningMissingItem     = "missing_item"
)

// NormalizedPeriod is one effective reporting period after normalization.
// For a restated period the effective items are the corrected figures while
// both the original and the corrected sources stay in NormalizedDocument.Sources.
type NormalizedPeriod struct {
	Period     string
	Currency   string
	Scale      string
	Restated   bool
	Items      map[string]float64
	ItemSource map[string]string
	SourceIDs  []string
}

// NormalizedDocument is the validated, ordered, auditable input to the
// deterministic ratio calculator.
type NormalizedDocument struct {
	Periods  []NormalizedPeriod
	Warnings []Warning
	Sources  []Source
}

// Normalize validates a document, resolves restatements, orders the periods
// and derives explicit warnings for restatements, currency changes and
// missing annual periods.
func Normalize(doc StatementDocument) (NormalizedDocument, error) {
	if err := ValidateDocument(doc); err != nil {
		return NormalizedDocument{}, err
	}
	result := NormalizedDocument{
		Warnings: []Warning{},
		Sources:  []Source{},
	}
	seenSources := map[string]bool{}
	addSources := func(sources []Source) {
		for _, s := range sources {
			if seenSources[s.ID] {
				continue
			}
			seenSources[s.ID] = true
			result.Sources = append(result.Sources, s)
		}
	}
	effective := map[string]NormalizedPeriod{}
	for _, p := range doc.Periods {
		addSources(p.Sources)
		np := buildNormalizedPeriod(p)
		if existing, ok := effective[p.Period]; ok {
			if !p.Restatement {
				return NormalizedDocument{}, fmt.Errorf("duplicate period %q without restatement flag", p.Period)
			}
			np.Restated = true
			effective[p.Period] = np
			result.Warnings = append(result.Warnings, Warning{
				Code:   WarningRestatement,
				Period: p.Period,
				Message: fmt.Sprintf(
					"period %s restated: corrected figures replace the earlier %s entry (original source %s, corrected source %s); both statements are kept in sources",
					p.Period, existing.Period, strings.Join(existing.SourceIDs, ", "), strings.Join(np.SourceIDs, ", ")),
			})
			continue
		}
		if p.Restatement {
			return NormalizedDocument{}, fmt.Errorf("restatement of %q without an earlier supplied period", p.Period)
		}
		effective[p.Period] = np
	}
	result.Periods = make([]NormalizedPeriod, 0, len(effective))
	for _, np := range effective {
		result.Periods = append(result.Periods, np)
	}
	sort.Slice(result.Periods, func(i, j int) bool {
		a, _ := parsePeriod(result.Periods[i].Period)
		b, _ := parsePeriod(result.Periods[j].Period)
		return comparePeriodIDs(a, b) < 0
	})
	for i := 1; i < len(result.Periods); i++ {
		prev, next := result.Periods[i-1], result.Periods[i]
		if prev.Currency != next.Currency {
			result.Warnings = append(result.Warnings, Warning{
				Code:   WarningCurrencyChange,
				Period: next.Period,
				Message: fmt.Sprintf(
					"currency changed from %s in %s to %s in %s; ratios stay dimensionless, but currency amounts are not directly comparable",
					prev.Currency, prev.Period, next.Currency, next.Period),
			})
		}
		a, _ := parsePeriod(prev.Period)
		b, _ := parsePeriod(next.Period)
		if a.Rank == 0 && b.Rank == 0 && b.Year-a.Year > 1 {
			for year := a.Year + 1; year < b.Year; year++ {
				result.Warnings = append(result.Warnings, Warning{
					Code:   WarningMissingPeriod,
					Period: strconv.Itoa(year),
					Message: fmt.Sprintf(
						"period %d is missing between %s and %s; trends span across the gap",
						year, prev.Period, next.Period),
				})
			}
		}
	}
	return result, nil
}

func buildNormalizedPeriod(p FinancialPeriod) NormalizedPeriod {
	np := NormalizedPeriod{
		Period:     p.Period,
		Currency:   p.Currency,
		Scale:      p.Scale,
		Restated:   p.Restatement,
		Items:      map[string]float64{},
		ItemSource: map[string]string{},
	}
	seenSource := map[string]bool{}
	for _, st := range p.Statements {
		if !seenSource[st.SourceID] {
			seenSource[st.SourceID] = true
			np.SourceIDs = append(np.SourceIDs, st.SourceID)
		}
		for _, line := range st.Items {
			np.Items[line.Item] = line.Value
			np.ItemSource[line.Item] = st.SourceID
		}
	}
	if np.SourceIDs == nil {
		np.SourceIDs = []string{}
	}
	return np
}
