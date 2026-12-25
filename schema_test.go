package main

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func validDocument() StatementDocument {
	return StatementDocument{
		Periods: []FinancialPeriod{
			{
				Period:   "2024",
				Currency: "USD",
				Scale:    "thousands",
				Sources: []Source{
					{ID: "src-bs-2024", Title: "Balance sheet 2024", Locator: "balance_sheet"},
					{ID: "src-is-2024", Title: "Income statement 2024", Locator: "income_statement"},
				},
				Statements: []Statement{
					{Kind: KindBalanceSheet, SourceID: "src-bs-2024", Items: []StatementLine{
						{Item: ItemCurrentAssets, Value: 100},
						{Item: ItemInventory, Value: 20},
						{Item: ItemCashAndEquivalents, Value: 30},
						{Item: ItemCurrentLiabilities, Value: 50},
						{Item: ItemTotalAssets, Value: 200},
						{Item: ItemTotalDebt, Value: 60},
						{Item: ItemTotalEquity, Value: 100},
					}},
					{Kind: KindIncomeStatement, SourceID: "src-is-2024", Items: []StatementLine{
						{Item: ItemRevenue, Value: 150},
						{Item: ItemCostOfGoodsSold, Value: 90},
						{Item: ItemOperatingIncome, Value: 25},
						{Item: ItemNetIncome, Value: 15},
					}},
				},
			},
		},
	}
}

func TestValidateDocumentAcceptsValidDocument(t *testing.T) {
	doc := validDocument()
	if err := ValidateDocument(doc); err != nil {
		t.Fatalf("valid document rejected: %v", err)
	}
}

func TestValidateDocumentRejectsInvalidDocuments(t *testing.T) {
	base := func() StatementDocument { return validDocument() }
	cases := []struct {
		name   string
		mutate func(*StatementDocument)
		want   string
	}{
		{"no periods", func(d *StatementDocument) { d.Periods = nil }, "at least one period"},
		{"empty period", func(d *StatementDocument) { d.Periods[0].Period = "" }, "period is required"},
		{"bad period month", func(d *StatementDocument) { d.Periods[0].Period = "2024-13" }, "invalid period"},
		{"bad period quarter", func(d *StatementDocument) { d.Periods[0].Period = "2024-Q5" }, "invalid period"},
		{"bad period text", func(d *StatementDocument) { d.Periods[0].Period = "FY24" }, "invalid period"},
		{"missing currency", func(d *StatementDocument) { d.Periods[0].Currency = "" }, "currency is required"},
		{"lowercase currency", func(d *StatementDocument) { d.Periods[0].Currency = "usd" }, "ISO 4217"},
		{"unknown scale", func(d *StatementDocument) { d.Periods[0].Scale = "billions" }, "scale"},
		{"no statements", func(d *StatementDocument) { d.Periods[0].Statements = nil }, "at least one statement"},
		{"unknown kind", func(d *StatementDocument) { d.Periods[0].Statements[0].Kind = "cash_flow" }, "unknown statement kind"},
		{"duplicate kind", func(d *StatementDocument) {
			d.Periods[0].Statements[1].Kind = KindBalanceSheet
		}, "duplicate statement kind"},
		{"no items", func(d *StatementDocument) { d.Periods[0].Statements[0].Items = nil }, "at least one item"},
		{"unknown item", func(d *StatementDocument) { d.Periods[0].Statements[0].Items[0].Item = "goodwill" }, "unknown item"},
		{"duplicate item", func(d *StatementDocument) {
			d.Periods[0].Statements[0].Items = append(d.Periods[0].Statements[0].Items, StatementLine{Item: ItemInventory, Value: 1})
		}, "duplicate item"},
		{"non finite value", func(d *StatementDocument) { d.Periods[0].Statements[0].Items[0].Value = math.NaN() }, "finite"},
		{"empty source id", func(d *StatementDocument) { d.Periods[0].Statements[0].SourceID = "" }, "sourceId is required"},
		{"unknown source id", func(d *StatementDocument) { d.Periods[0].Statements[0].SourceID = "missing" }, "unknown sourceId"},
		{"duplicate source id", func(d *StatementDocument) {
			d.Periods[0].Sources = append(d.Periods[0].Sources, Source{ID: "src-bs-2024"})
		}, "duplicate source id"},
		{"duplicate period", func(d *StatementDocument) {
			dup := d.Periods[0]
			d.Periods = append(d.Periods, dup)
		}, "duplicate period"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := base()
			tc.mutate(&doc)
			err := ValidateDocument(doc)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q does not contain %q", err.Error(), tc.want)
			}
		})
	}
}

func TestValidateDocumentAcceptsRestatementOnlyWithFlag(t *testing.T) {
	doc := validDocument()
	restated := doc.Periods[0]
	restated.Restatement = true
	restated.Statements = []Statement{
		{Kind: KindBalanceSheet, SourceID: "src-bs-2024-r", Items: restated.Statements[0].Items},
		{Kind: KindIncomeStatement, SourceID: "src-is-2024-r", Items: restated.Statements[1].Items},
	}
	restated.Sources = []Source{
		{ID: "src-bs-2024-r", Locator: "balance_sheet"},
		{ID: "src-is-2024-r", Locator: "income_statement"},
	}
	doc.Periods = append(doc.Periods, restated)
	if err := ValidateDocument(doc); err != nil {
		t.Fatalf("restated document rejected: %v", err)
	}
}

func TestReportMarshalsEverySliceAsArray(t *testing.T) {
	report := FinancialReport{}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(data), "null") {
		t.Fatalf("report JSON contains null slice: %s", data)
	}
	for _, key := range []string{"metrics", "trends", "risks", "questions", "sources", "warnings", "reviewReasons", "periods"} {
		if !strings.Contains(string(data), `"`+key+`":[]`) {
			t.Fatalf("expected empty array for %q in %s", key, data)
		}
	}
}
