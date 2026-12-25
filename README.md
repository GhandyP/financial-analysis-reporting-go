# 62 — Financial analysis and reporting

## Goal

Explain supplied financial figures with deterministic ratios and a clearly separated narrative.

## Run the current prototype

From this case directory:

```bash
export GOOGLE_API_KEY="your-key"
go run .
```

The shared `internal/adkhelper.Run` uses ADK Go v2.2.0, Gemini, and `gemini-flash-latest`; set `ADK_MODEL` to override the model.

Sample prompt:

```text
Calculate and explain the key ratios from this anonymized financial data. Show missing values explicitly.
```

## What exists now

- `main.go (exists)` sends financial text to one focused Gemini ADK agent. It does not calculate ratios deterministically, cite periods, or publish a report. This is intentionally text-only: no market or accounting system is connected.

## Missing elements

- **Contract:** Define `FinancialPeriod{period, statements}` -> `FinancialReport{metrics, trends, risks, questions, sources}`.
- **ADK layer:** Add a read-only financial-data tool and output schema; keep all arithmetic in Go outside the model.
- **Domain boundary:** Add statement import, ratio calculator, currency/period normalizer, and report-export adapters.
- **Fixtures and safety:** Test zero denominators, restatements, currencies, missing periods, and human review for high-impact conclusions.

## Target structure

```text
62-financial-analysis-reporting/
├── main.go (exists)
├── README.md (exists)
├── schema.go (next)
├── ratios.go (next)
├── adapters/financial_data.go (next)
├── testdata/statements.json (next)
└── main_test.go (next)
```

## Implementation order

1. Define statement, metric, period, source, and risk contracts.
2. Implement and table-test ratios in pure Go.
3. Add read-only data retrieval and schema-constrained explanation.
4. Test missing periods, zero denominators, currency changes, and restatements.
5. Export a reviewable report; never let prose change a financial value.

## Done when

- [ ] Every metric matches the deterministic calculator.
- [ ] Period, currency, and source are visible for every conclusion.
- [ ] Edge-case fixtures pass without crashes.
- [ ] Report publication requires qualified human review.

## Next improvement

Build the pure ratio package and compare its result with one fixture.
