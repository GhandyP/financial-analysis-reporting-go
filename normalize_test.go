package main

import (
	"strings"
	"testing"
)

func periodDoc(period, currency string, revenue, currentAssets float64) FinancialPeriod {
	return FinancialPeriod{
		Period:   period,
		Currency: currency,
		Sources: []Source{
			{ID: "src-bs-" + period, Locator: "balance_sheet"},
			{ID: "src-is-" + period, Locator: "income_statement"},
		},
		Statements: []Statement{
			{Kind: KindBalanceSheet, SourceID: "src-bs-" + period, Items: []StatementLine{
				{Item: ItemCurrentAssets, Value: currentAssets},
				{Item: ItemCurrentLiabilities, Value: 50},
			}},
			{Kind: KindIncomeStatement, SourceID: "src-is-" + period, Items: []StatementLine{
				{Item: ItemRevenue, Value: revenue},
			}},
		},
	}
}

func TestNormalizeSortsPeriodsAndFlagsMissingYear(t *testing.T) {
	doc := StatementDocument{Periods: []FinancialPeriod{
		periodDoc("2025", "USD", 200, 120),
		periodDoc("2023", "USD", 100, 90),
	}}
	normalized, err := Normalize(doc)
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	if len(normalized.Periods) != 2 {
		t.Fatalf("expected 2 periods, got %d", len(normalized.Periods))
	}
	if normalized.Periods[0].Period != "2023" || normalized.Periods[1].Period != "2025" {
		t.Fatalf("periods not sorted: %+v", normalized.Periods)
	}
	found := false
	for _, w := range normalized.Warnings {
		if w.Code == WarningMissingPeriod && w.Period == "2024" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing_period warning for 2024, got %+v", normalized.Warnings)
	}
}

func TestNormalizeRestatementKeepsBothAndUsesCorrectedFigure(t *testing.T) {
	original := periodDoc("2024", "USD", 150, 100)
	restated := periodDoc("2024", "USD", 180, 100)
	restated.Restatement = true
	restated.Sources = []Source{
		{ID: "src-bs-2024-r", Locator: "balance_sheet"},
		{ID: "src-is-2024-r", Locator: "income_statement"},
	}
	restated.Statements = []Statement{
		{Kind: KindBalanceSheet, SourceID: "src-bs-2024-r", Items: restated.Statements[0].Items},
		{Kind: KindIncomeStatement, SourceID: "src-is-2024-r", Items: restated.Statements[1].Items},
	}
	doc := StatementDocument{Periods: []FinancialPeriod{original, restated}}
	normalized, err := Normalize(doc)
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	if len(normalized.Periods) != 1 {
		t.Fatalf("expected one effective period, got %d", len(normalized.Periods))
	}
	if got := normalized.Periods[0].Items[ItemRevenue]; got != 180 {
		t.Fatalf("expected corrected revenue 180, got %v", got)
	}
	restatementWarnings := 0
	for _, w := range normalized.Warnings {
		if w.Code == WarningRestatement {
			restatementWarnings++
		}
	}
	if restatementWarnings != 1 {
		t.Fatalf("expected one restatement warning, got %d: %+v", restatementWarnings, normalized.Warnings)
	}
	sourceIDs := map[string]bool{}
	for _, s := range normalized.Sources {
		sourceIDs[s.ID] = true
	}
	for _, want := range []string{"src-is-2024", "src-bs-2024", "src-is-2024-r", "src-bs-2024-r"} {
		if !sourceIDs[want] {
			t.Fatalf("expected source %q to be kept, got %+v", want, normalized.Sources)
		}
	}
}

func TestNormalizeFlagsCurrencyChange(t *testing.T) {
	doc := StatementDocument{Periods: []FinancialPeriod{
		periodDoc("2023", "USD", 100, 90),
		periodDoc("2024", "EUR", 120, 100),
	}}
	normalized, err := Normalize(doc)
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	found := false
	for _, w := range normalized.Warnings {
		if w.Code == WarningCurrencyChange && w.Period == "2024" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected currency_change warning, got %+v", normalized.Warnings)
	}
	if normalized.Periods[1].Currency != "EUR" {
		t.Fatalf("expected EUR currency on 2024, got %q", normalized.Periods[1].Currency)
	}
}

func TestNormalizeRejectsInvalidDocument(t *testing.T) {
	_, err := Normalize(StatementDocument{})
	if err == nil || !strings.Contains(err.Error(), "at least one period") {
		t.Fatalf("expected validation error, got %v", err)
	}
}
