package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Canonical statement kinds.
const (
	KindBalanceSheet    = "balance_sheet"
	KindIncomeStatement = "income_statement"
)

// Canonical statement item keys. Every ratio input is one of these keys.
const (
	ItemRevenue            = "revenue"
	ItemCostOfGoodsSold    = "cost_of_goods_sold"
	ItemOperatingIncome    = "operating_income"
	ItemNetIncome          = "net_income"
	ItemCurrentAssets      = "current_assets"
	ItemInventory          = "inventory"
	ItemCashAndEquivalents = "cash_and_equivalents"
	ItemCurrentLiabilities = "current_liabilities"
	ItemTotalAssets        = "total_assets"
	ItemTotalDebt          = "total_debt"
	ItemTotalEquity        = "total_equity"
)

// Metric status values.
const (
	MetricStatusOK      = "ok"
	MetricStatusMissing = "missing"
)

var (
	allowedStatementKinds = map[string]bool{
		KindBalanceSheet:    true,
		KindIncomeStatement: true,
	}
	allowedItems = map[string]bool{
		ItemRevenue:            true,
		ItemCostOfGoodsSold:    true,
		ItemOperatingIncome:    true,
		ItemNetIncome:          true,
		ItemCurrentAssets:      true,
		ItemInventory:          true,
		ItemCashAndEquivalents: true,
		ItemCurrentLiabilities: true,
		ItemTotalAssets:        true,
		ItemTotalDebt:          true,
		ItemTotalEquity:        true,
	}
	allowedScales = map[string]bool{
		"":          true,
		"units":     true,
		"thousands": true,
		"millions":  true,
	}
	currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)
	periodPattern   = regexp.MustCompile(`^(\d{4})(?:-(Q[1-4]|0[1-9]|1[0-2]))?$`)
)

// Source cites where a statement came from inside the supplied document.
type Source struct {
	ID      string `json:"id"`
	Title   string `json:"title,omitempty"`
	Locator string `json:"locator,omitempty"`
}

// StatementLine is one item of a financial statement.
type StatementLine struct {
	Item  string  `json:"item"`
	Value float64 `json:"value"`
}

// Statement is one financial statement (balance sheet or income statement)
// with the canonical items it reports.
type Statement struct {
	Kind     string          `json:"kind"`
	SourceID string          `json:"sourceId"`
	Items    []StatementLine `json:"items"`
}

// FinancialPeriod is one reporting period of supplied statements.
// A restatement entry repeats the period label of an earlier entry and
// carries Restatement=true; the normalizer keeps both entries and flags it.
type FinancialPeriod struct {
	Period      string      `json:"period"`
	Currency    string      `json:"currency"`
	Scale       string      `json:"scale,omitempty"`
	Restatement bool        `json:"restatement,omitempty"`
	Statements  []Statement `json:"statements"`
	Sources     []Source    `json:"sources,omitempty"`
}

// StatementDocument is the input contract: FinancialPeriod{period, statements}.
type StatementDocument struct {
	Periods []FinancialPeriod `json:"periods"`
}

// Metric is one deterministic calculation with its period, currency and source.
// Value is nil exactly when Status is "missing".
type Metric struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Category string   `json:"category"`
	Period   string   `json:"period"`
	Currency string   `json:"currency"`
	Unit     string   `json:"unit"`
	Value    *float64 `json:"value"`
	Formula  string   `json:"formula"`
	Inputs   []string `json:"inputs"`
	Sources  []string `json:"sources"`
	Status   string   `json:"status"`
	Reason   string   `json:"reason,omitempty"`
}

// Trend is one period-over-period change of a metric.
type Trend struct {
	MetricID   string   `json:"metricId"`
	FromPeriod string   `json:"fromPeriod"`
	ToPeriod   string   `json:"toPeriod"`
	FromValue  *float64 `json:"fromValue"`
	ToValue    *float64 `json:"toValue"`
	Change     *float64 `json:"change"`
	ChangePct  *float64 `json:"changePct"`
	Direction  string   `json:"direction"`
	Reason     string   `json:"reason,omitempty"`
}

// Risk is a deterministic finding derived from computed metrics or warnings.
type Risk struct {
	ID       string `json:"id"`
	Period   string `json:"period"`
	Severity string `json:"severity"`
	Title    string `json:"title"`
	Detail   string `json:"detail"`
	Source   string `json:"source"`
}

// Question is a deterministic follow-up derived from findings.
type Question struct {
	ID     string `json:"id"`
	Period string `json:"period"`
	Text   string `json:"text"`
	Source string `json:"source"`
}

// Warning records a data condition that affects interpretation.
type Warning struct {
	Code    string `json:"code"`
	Period  string `json:"period,omitempty"`
	Message string `json:"message"`
}

// Narrative is the model-produced explanation. It carries text only: no field
// can change a computed metric value.
type Narrative struct {
	Summary string              `json:"summary"`
	Metrics []MetricExplanation `json:"metrics"`
	Trends  string              `json:"trends"`
	Risks   string              `json:"risks"`
}

// MetricExplanation explains one deterministic metric by its ID.
type MetricExplanation struct {
	MetricID    string `json:"metricId"`
	Explanation string `json:"explanation"`
}

// FinancialReport is the output contract of the deterministic calculator
// merged with the optional narrative.
type FinancialReport struct {
	Periods        []string   `json:"periods"`
	Metrics        []Metric   `json:"metrics"`
	Trends         []Trend    `json:"trends"`
	Risks          []Risk     `json:"risks"`
	Questions      []Question `json:"questions"`
	Sources        []Source   `json:"sources"`
	Warnings       []Warning  `json:"warnings"`
	ReviewRequired bool       `json:"reviewRequired"`
	ReviewReasons  []string   `json:"reviewReasons"`
	ReviewedBy     string     `json:"reviewedBy,omitempty"`
	Narrative      *Narrative `json:"narrative,omitempty"`
}

// MarshalJSON keeps every report array present as [] and never as null.
func (r FinancialReport) MarshalJSON() ([]byte, error) {
	type alias FinancialReport
	copy := alias(r)
	if copy.Periods == nil {
		copy.Periods = []string{}
	}
	if copy.Metrics == nil {
		copy.Metrics = []Metric{}
	}
	if copy.Trends == nil {
		copy.Trends = []Trend{}
	}
	if copy.Risks == nil {
		copy.Risks = []Risk{}
	}
	if copy.Questions == nil {
		copy.Questions = []Question{}
	}
	if copy.Sources == nil {
		copy.Sources = []Source{}
	}
	if copy.Warnings == nil {
		copy.Warnings = []Warning{}
	}
	if copy.ReviewReasons == nil {
		copy.ReviewReasons = []string{}
	}
	if copy.Narrative != nil && copy.Narrative.Metrics == nil {
		narrative := *copy.Narrative
		narrative.Metrics = []MetricExplanation{}
		copy.Narrative = &narrative
	}
	return json.Marshal(copy)
}

// periodID is the parsed ordering key of a period label.
type periodID struct {
	Year  int
	Rank  int // 0 annual, 1..4 quarter, 5..16 month
	Label string
}

func parsePeriod(label string) (periodID, error) {
	matches := periodPattern.FindStringSubmatch(label)
	if matches == nil {
		return periodID{}, fmt.Errorf("invalid period %q: expected YYYY, YYYY-Qn or YYYY-MM", label)
	}
	year, err := strconv.Atoi(matches[1])
	if err != nil {
		return periodID{}, fmt.Errorf("invalid period %q: %v", label, err)
	}
	id := periodID{Year: year, Rank: 0, Label: label}
	sub := matches[2]
	switch {
	case sub == "":
		id.Rank = 0
	case strings.HasPrefix(sub, "Q"):
		quarter, err := strconv.Atoi(strings.TrimPrefix(sub, "Q"))
		if err != nil {
			return periodID{}, fmt.Errorf("invalid period %q: %v", label, err)
		}
		id.Rank = quarter
	default:
		month, err := strconv.Atoi(sub)
		if err != nil {
			return periodID{}, fmt.Errorf("invalid period %q: %v", label, err)
		}
		id.Rank = 4 + month
	}
	return id, nil
}

func comparePeriodIDs(a, b periodID) int {
	if a.Year != b.Year {
		if a.Year < b.Year {
			return -1
		}
		return 1
	}
	return a.Rank - b.Rank
}

// ValidateDocument validates a whole input document against the contract.
func ValidateDocument(doc StatementDocument) error {
	if len(doc.Periods) == 0 {
		return errors.New("document must contain at least one period")
	}
	seen := map[string]bool{}
	for i, p := range doc.Periods {
		if err := ValidatePeriod(p); err != nil {
			return fmt.Errorf("periods[%d]: %w", i, err)
		}
		if seen[p.Period] {
			if !p.Restatement {
				return fmt.Errorf("periods[%d]: duplicate period %q without restatement flag", i, p.Period)
			}
		} else if p.Restatement {
			return fmt.Errorf("periods[%d]: restatement of %q without an earlier supplied period", i, p.Period)
		}
		seen[p.Period] = true
	}
	return nil
}

// ValidatePeriod validates one reporting period entry.
func ValidatePeriod(p FinancialPeriod) error {
	if strings.TrimSpace(p.Period) == "" {
		return errors.New("period is required")
	}
	if _, err := parsePeriod(p.Period); err != nil {
		return err
	}
	if strings.TrimSpace(p.Currency) == "" {
		return errors.New("currency is required")
	}
	if !currencyPattern.MatchString(p.Currency) {
		return fmt.Errorf("currency %q must be a 3-letter uppercase ISO 4217 code", p.Currency)
	}
	if !allowedScales[p.Scale] {
		return fmt.Errorf("unknown scale %q: expected units, thousands or millions", p.Scale)
	}
	if len(p.Statements) == 0 {
		return errors.New("period must contain at least one statement")
	}
	sourceIDs := map[string]bool{}
	for _, s := range p.Sources {
		if strings.TrimSpace(s.ID) == "" {
			return errors.New("source id is required")
		}
		if sourceIDs[s.ID] {
			return fmt.Errorf("duplicate source id %q", s.ID)
		}
		sourceIDs[s.ID] = true
	}
	kinds := map[string]bool{}
	for _, st := range p.Statements {
		if !allowedStatementKinds[st.Kind] {
			return fmt.Errorf("unknown statement kind %q", st.Kind)
		}
		if kinds[st.Kind] {
			return fmt.Errorf("duplicate statement kind %q in period %q", st.Kind, p.Period)
		}
		kinds[st.Kind] = true
		if strings.TrimSpace(st.SourceID) == "" {
			return fmt.Errorf("statement %q: sourceId is required", st.Kind)
		}
		if !sourceIDs[st.SourceID] {
			return fmt.Errorf("statement %q: unknown sourceId %q", st.Kind, st.SourceID)
		}
		if len(st.Items) == 0 {
			return fmt.Errorf("statement %q must contain at least one item", st.Kind)
		}
		items := map[string]bool{}
		for _, line := range st.Items {
			if !allowedItems[line.Item] {
				return fmt.Errorf("statement %q: unknown item %q", st.Kind, line.Item)
			}
			if items[line.Item] {
				return fmt.Errorf("statement %q: duplicate item %q", st.Kind, line.Item)
			}
			items[line.Item] = true
			if math.IsNaN(line.Value) || math.IsInf(line.Value, 0) {
				return fmt.Errorf("statement %q item %q: value must be finite", st.Kind, line.Item)
			}
		}
	}
	return nil
}
