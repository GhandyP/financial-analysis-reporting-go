# financial-analysis-reporting-go

Deterministic Go ratio engine for supplied financial statements plus a schema-constrained
Google ADK (Go v2) explanation agent. Every number is computed in Go; the model writes text
only and can never change a financial value.

[![ci](https://github.com/GhandyP/financial-analysis-reporting-go/actions/workflows/ci.yml/badge.svg)](https://github.com/GhandyP/financial-analysis-reporting-go/actions/workflows/ci.yml)

## What it does

1. **Import** one statement document (`FinancialPeriod{period, statements}`) with strict JSON decoding: unknown fields, unknown items and non-finite numbers are rejected.
2. **Normalize** periods and currencies: sorts periods, resolves restatements (both statements are kept as sources and flagged), and emits explicit `currency_change` and `missing_period` warnings.
3. **Calculate** 11 ratios per period in pure Go. A zero denominator or missing input yields an explicit `status: "missing"` metric with a reason, never `NaN` or `Inf`.
4. **Derive findings** deterministically: period-over-period trends, risks and follow-up questions come only from computed metrics and warnings, never from model prose.
5. **Explain** through a Google ADK (Go v2.9.2) agent with one read-only function tool (`read_financial_data`) and a text-only output schema (`summary`, `metrics[{metricId, explanation}]`, `trends`, `risks`). A drift guard rejects any narrative that omits a metric, invents a metric, leaves a category empty, or states a number that is not one of the computed figures.
6. **Export** a reviewable JSON or Markdown report. A report with a missing metric, a restatement or a high-severity risk requires qualified human review (`-approve -reviewer`).

## Contract

Input — `FinancialPeriod{period, statements}` (`StatementDocument`):

```json
{
  "periods": [
    {
      "period": "2024",
      "currency": "USD",
      "scale": "thousands",
      "sources": [{"id": "src-bs-2024", "locator": "balance_sheet"}, {"id": "src-is-2024", "locator": "income_statement"}],
      "statements": [
        {"kind": "balance_sheet", "sourceId": "src-bs-2024", "items": [
          {"item": "current_assets", "value": 600},
          {"item": "inventory", "value": 120},
          {"item": "cash_and_equivalents", "value": 200},
          {"item": "current_liabilities", "value": 300},
          {"item": "total_assets", "value": 1400},
          {"item": "total_debt", "value": 420},
          {"item": "total_equity", "value": 850}
        ]},
        {"kind": "income_statement", "sourceId": "src-is-2024", "items": [
          {"item": "revenue", "value": 1200},
          {"item": "cost_of_goods_sold", "value": 700},
          {"item": "operating_income", "value": 260},
          {"item": "net_income", "value": 170}
        ]}
      ]
    }
  ]
}
```

- `period`: `YYYY`, `YYYY-Qn` or `YYYY-MM`.
- `currency`: 3-letter uppercase ISO 4217 code.
- `scale` (optional): `units`, `thousands` or `millions`; ratios are scale-invariant.
- `statements[].kind`: `balance_sheet` or `income_statement`; each item is one of the canonical keys below.
- A later entry with the same `period` is accepted only with `"restatement": true`; it replaces the earlier figures for calculation and keeps both statements in `sources`.

Output — `FinancialReport{metrics, trends, risks, questions, sources}`:

```json
{
  "periods": ["2023", "2024"],
  "metrics": [
    {
      "id": "current_ratio", "name": "Current ratio", "category": "liquidity",
      "period": "2024", "currency": "USD", "unit": "ratio", "value": 2,
      "formula": "current_assets / current_liabilities",
      "inputs": ["current_assets", "current_liabilities"],
      "sources": ["src-bs-2024"], "status": "ok"
    }
  ],
  "trends": [
    {"metricId": "current_ratio", "fromPeriod": "2023", "toPeriod": "2024",
     "fromValue": 2, "toValue": 2, "change": 0, "changePct": 0, "direction": "flat"}
  ],
  "risks": [],
  "questions": [],
  "sources": [{"id": "src-bs-2024", "title": "Balance sheet 2024", "locator": "balance_sheet"}],
  "warnings": [],
  "reviewRequired": false,
  "reviewReasons": []
}
```

Every metric carries its period, currency, formula, inputs and source IDs. Missing metrics keep
`"value": null` with `"status": "missing"` and a reason. With the narrative attached, the report
also carries `"narrative": {"summary", "metrics", "trends", "risks"}` and, after human approval,
`"reviewedBy"`. Every array is serialized as `[]`, never `null`.

## Ratio table

Values are rounded deterministically: ratios to 4 decimals, percentages to 2 decimals.

| ID | Category | Unit | Formula |
| --- | --- | --- | --- |
| `current_ratio` | liquidity | ratio | `current_assets / current_liabilities` |
| `quick_ratio` | liquidity | ratio | `(current_assets - inventory) / current_liabilities` |
| `cash_ratio` | liquidity | ratio | `cash_and_equivalents / current_liabilities` |
| `debt_to_equity` | leverage | ratio | `total_debt / total_equity` |
| `debt_to_assets` | leverage | ratio | `total_debt / total_assets` |
| `gross_margin` | profitability | percent | `(revenue - cost_of_goods_sold) / revenue` |
| `operating_margin` | profitability | percent | `operating_income / revenue` |
| `net_margin` | profitability | percent | `net_income / revenue` |
| `roa` | profitability | percent | `net_income / total_assets` |
| `roe` | profitability | percent | `net_income / total_equity` |
| `asset_turnover` | efficiency | ratio | `revenue / total_assets` |

Canonical item keys: `revenue`, `cost_of_goods_sold`, `operating_income`, `net_income`,
`current_assets`, `inventory`, `cash_and_equivalents`, `current_liabilities`, `total_assets`,
`total_debt`, `total_equity`.

## Warning codes, risks and review gate

| Warning code | Meaning |
| --- | --- |
| `missing_item` | A ratio input item is absent; the metric is `missing` with reason `missing_item`. |
| `zero_denominator` | A ratio denominator is zero; the metric is `missing` with reason `zero_denominator`. |
| `restatement` | A period was restated; corrected figures are used and both statements stay in `sources`. |
| `currency_change` | Consecutive periods use different currencies; ratios stay dimensionless but amounts are not directly comparable. |
| `missing_period` | An annual period is absent between two supplied periods; trends span the gap explicitly. |

Deterministic risk rules: `liquidity_shortfall` (current ratio below 1.0, high),
`negative_profitability` (any profitability margin below zero, high), `high_leverage`
(debt-to-equity above 1.0, medium), `incomplete_data` (any missing metric in a period, medium),
plus `restatement`, `currency_change` and `missing_period` from warnings. Each risk produces a
follow-up question, and each missing metric produces its own question.

**Review gate.** `reviewRequired` is true when there is any missing metric, any restatement, or
any high-severity risk. Such a report is only published with `-approve -reviewer "<name or role>"`;
`reviewedBy` is recorded on the report. Without approval the command exits `3` and writes nothing.
No model output is involved in the gate.

## Run

```bash
export GOOGLE_API_KEY="your-key"           # only for the AI explanation
go run . -input examples/statements.json   # JSON report with narrative on stdout
```

Deterministic path without a model key:

```bash
go run . -input examples/statements.json -no-narrative
go run . -input examples/statements.json -no-narrative -format markdown -export report.md
cat testdata/statements.json | go run . -no-narrative -format markdown
go run . -input testdata/missing_items.json -no-narrative          # exit 3, review required
go run . -input testdata/missing_items.json -no-narrative -approve -reviewer "A. Analyst, CPA"
```

Flags:

| Flag | Default | Meaning |
| --- | --- | --- |
| `-input` | `-` | Statement document path, or `-` for stdin. |
| `-format` | `json` | Output format: `json` or `markdown`. |
| `-export` | `-` | Output path, or `-` for stdout. |
| `-no-narrative` | false | Skip the ADK explanation and emit the deterministic report only. |
| `-approve` | false | Publish a report that requires review (requires `-reviewer`). |
| `-reviewer` | — | Name or role of the qualified human reviewer. |
| `-model` | — | Gemini model name; overrides `ADK_MODEL` (default `gemini-flash-latest`). |

Environment: `GOOGLE_API_KEY` (required for the explanation, not for `-no-narrative`) and
`ADK_MODEL` (default model name).

Exit codes: `0` report produced, `1` input/model/export error, `2` usage error, `3` report
requires qualified human review.

## Layout

```text
.
├── main.go                 CLI (flags, exit codes, review gate)
├── schema.go               contract types, validation, period parsing
├── import.go               strict statement document decoding
├── normalize.go            period ordering, restatements, currency/period warnings
├── ratios.go               pure deterministic ratio calculator
├── findings.go             trends, deterministic risks and questions
├── report.go               report assembly, narrative drift guard, review gate
├── export.go               JSON and Markdown renderers
├── agent.go                ADK narrator: output schema, prompt, read-only tool wiring
├── adapters/financial_data.go  read-only ADK function tool over the computed snapshot
├── testdata/               fixtures (clean, zero denominators, restatement, currency change,
│                           missing periods, missing items) and golden reports
├── examples/               example statements and generated golden reports
├── odd/tasks/              ODD feature plan and evidence log
└── .legacy-prototype/      original case-62 README and prototype main.go (not built)
```

## Verification

Requires Go 1.26.10 or newer (module `go` directive; with `GOTOOLCHAIN=auto` older toolchains
fetch the declared one automatically).

```bash
gofmt -l .
go vet ./...
go build ./...
go test ./... -count=1
```

The suite covers the contract validation, strict import, normalization warnings, all 11 ratios
per fixture period, zero denominators, missing items, restatements, currency changes, missing
periods, trend directions, deterministic findings, the read-only ADK tool, the ADK narrator with
an injected fake model (offline), narrative drift rejection, JSON/Markdown golden files, the
review gate and every CLI exit code. The live Gemini round trip
(`TestExplainLiveSkippedWithoutKey`) runs only when `GOOGLE_API_KEY` is set; when the key is
absent it skips and the live call is **not** claimed as verified — the ADK wiring is verified
offline with an injected model.

## Scope and safety

- This is a text-and-JSON prototype over statements supplied by the user: no market data,
  accounting system, bank or ERP is connected.
- The agent has exactly one read-only tool and no write tools; no network is called by the
  deterministic path.
- The narrative schema contains no numeric fields, and the drift guard rejects prose that states
  a number not produced by the calculator, so prose can never change a financial value.
- Reports never include investment advice or decisions; high-impact conclusions require
  qualified human review before publication.
- No secrets are read from files; only the `GOOGLE_API_KEY` environment variable is used for the
  live model path.

## License

MIT — see [LICENSE](LICENSE).

The original case-62 README and prototype are preserved verbatim in `.legacy-prototype/` for
provenance. The delivery plan and evidence live in `odd/tasks/financial-analysis-reporting-go.md`.
