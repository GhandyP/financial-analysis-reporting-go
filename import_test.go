package main

import (
	"strings"
	"testing"
)

const minimalDocumentJSON = `{
  "periods": [
    {
      "period": "2024",
      "currency": "USD",
      "sources": [{"id": "src-bs", "locator": "balance_sheet"}, {"id": "src-is", "locator": "income_statement"}],
      "statements": [
        {"kind": "balance_sheet", "sourceId": "src-bs", "items": [{"item": "current_assets", "value": 100}]},
        {"kind": "income_statement", "sourceId": "src-is", "items": [{"item": "revenue", "value": 150}]}
      ]
    }
  ]
}`

func TestDecodeDocumentAcceptsValidJSON(t *testing.T) {
	doc, err := DecodeDocument(strings.NewReader(minimalDocumentJSON))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(doc.Periods) != 1 || doc.Periods[0].Period != "2024" {
		t.Fatalf("unexpected document: %+v", doc)
	}
	if doc.Periods[0].Statements[0].Items[0].Item != ItemCurrentAssets {
		t.Fatalf("unexpected item: %+v", doc.Periods[0].Statements[0].Items[0])
	}
}

func TestDecodeDocumentRejectsInvalidInput(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"unknown field", `{"periods": [], "extra": true}`, "unknown field"},
		{"malformed", `{"periods": [`, "unexpected EOF"},
		{"trailing data", minimalDocumentJSON + ` {}`, "trailing data"},
		{"unknown nested field", strings.Replace(minimalDocumentJSON, `"currency": "USD"`, `"currency": "USD", "note": "x"`, 1), "unknown field"},
		{"invalid document", `{"periods": []}`, "at least one period"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := DecodeDocument(strings.NewReader(tc.in))
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q does not contain %q", err.Error(), tc.want)
			}
		})
	}
}

func TestLoadDocumentReadsFixture(t *testing.T) {
	doc, err := LoadDocument("testdata/statements.json")
	if err != nil {
		t.Fatalf("load fixture: %v", err)
	}
	if len(doc.Periods) != 2 {
		t.Fatalf("expected 2 periods in fixture, got %d", len(doc.Periods))
	}
	normalized, err := Normalize(doc)
	if err != nil {
		t.Fatalf("normalize fixture: %v", err)
	}
	if len(normalized.Warnings) != 0 {
		t.Fatalf("clean fixture must carry no warnings, got %+v", normalized.Warnings)
	}
}
