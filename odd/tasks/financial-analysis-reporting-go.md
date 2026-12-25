# financial-analysis-reporting-go — v1 deterministic financial analysis and reporting

Public Go portfolio project (case 62): a deterministic Go ratio engine over supplied financial statements
plus a Google ADK (Go v2) agent that explains the computed metrics with a schema-constrained narrative.
All arithmetic stays in Go; prose never changes a financial value.
Repo: `github.com/GhandyP/financial-analysis-reporting-go` (public, MIT). Work lands on `main`, one work-unit commit per task.

## Specs

S1 — README "Goal" (verbatim): "Explain supplied financial figures with deterministic ratios and a clearly separated narrative."

S2 — README "Missing elements" → Contract (verbatim): "**Contract:** Define `FinancialPeriod{period, statements}` -> `FinancialReport{metrics, trends, risks, questions, sources}`."

S3 — README "Missing elements" → ADK layer (verbatim): "**ADK layer:** Add a read-only financial-data tool and output schema; keep all arithmetic in Go outside the model."

S4 — README "Missing elements" → Domain boundary (verbatim): "**Domain boundary:** Add statement import, ratio calculator, currency/period normalizer, and report-export adapters."

S5 — README "Missing elements" → Fixtures and safety (verbatim): "**Fixtures and safety:** Test zero denominators, restatements, currencies, missing periods, and human review for high-impact conclusions."

S6 — README "Implementation order" (verbatim, five steps): "1. Define statement, metric, period, source, and risk contracts." / "2. Implement and table-test ratios in pure Go." / "3. Add read-only data retrieval and schema-constrained explanation." / "4. Test missing periods, zero denominators, currency changes, and restatements." / "5. Export a reviewable report; never let prose change a financial value."

S7 — README "Done when" (verbatim): "Every metric matches the deterministic calculator." / "Period, currency, and source are visible for every conclusion." / "Edge-case fixtures pass without crashes." / "Report publication requires qualified human review."

S8 — README "Target structure" (verbatim):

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

S9 — README "What exists now" (verbatim): "`main.go (exists)` sends financial text to one focused Gemini ADK agent. It does not calculate ratios deterministically, cite periods, or publish a report. This is intentionally text-only: no market or accounting system is connected."

S10 — user request (verbatim): "crea odd para hacer este proyecto de go y adk para mi portafolio como hemos hecho anteriormente , con masxima calidad, con la mayor cantidad de pasos detallado para que no falten elementos ni estructuras"

S11 — user answers (verbatim labels, one batch): repo/module `financial-analysis-reporting-go`; license `MIT`; scope `Todo el README (recomendado)`; delivery `con el cli de gh y git crea el propio protecto publico y si en main`.

S12 — README "Run the current prototype" (verbatim): "The shared `internal/adkhelper.Run` uses ADK Go v2.2.0, Gemini, and `gemini-flash-latest`; set `ADK_MODEL` to override the model." Sample prompt (verbatim): "Calculate and explain the key ratios from this anonymized financial data. Show missing values explicitly."

Non-goals (v1, from S9 and the prototype agent instruction): no market or accounting system connection, no write tools bound to the agent, no investment advice or decisions, no automatic publication of reports outside the explicit human-review gate.

## Tasks

| ID | Task | Specs | Route | Commit |
| --- | --- | --- | --- | --- |
| T1 | Bootstrap public repo: `git init -b main` in the case directory; MIT `LICENSE`; `.gitignore` (Go build artifacts, `.env`, coverage files); archive the case-62 `README.md` and prototype `main.go` verbatim under `.legacy-prototype/`; `gh repo create GhandyP/financial-analysis-reporting-go --public --source=. --remote=origin --push` on `main`; add repo topics (`go`, `google-adk`, `gemini`, `ai-agents`, `finance`) | S10, S11 | inline | — |
| T2 | Standalone Go module `github.com/GhandyP/financial-analysis-reporting-go`: own `go.mod`/`go.sum`, ADK Go v2 pinned to the cache-verified `v2.9.2` (go directive `1.26.10`, resolved offline by cached toolchain `go1.26.11` via `GOTOOLCHAIN=auto`, see L4), rewrite `main.go` off the unbuildable private `internal/adkhelper`, keep `.legacy-prototype/` out of the build (dot directory ignored by the Go tool) | S9, S10, S11 | inline | — |
| T3 | Contract types, JSON tags and validation in `schema.go` with RED tests: `FinancialPeriod{period, statements}`, statement line items, `Metric` (id, name, value, unit/currency, period, formula, source ref, status), `Trend`, `Risk`, `Question`, `Source`, `FinancialReport{metrics, trends, risks, questions, sources}`; reject missing period, missing currency, unknown statement kind and non-finite numbers; every exported slice marshals as `[]`, never `null` | S2, S6 (step 1), S7 | inline | — |
| T4 | Statement import adapter (`import.go`) and `testdata/statements.json`: strict JSON decode (`DisallowUnknownFields`), multi-statement and multi-period documents, validation through T3, deterministic ordering; table tests for valid and rejected documents | S4, S6 (step 1), S8 | inline | — |
| T5 | Currency and period normalizer (`normalize.go`): functional-currency tagging per statement, no implicit FX conversion (a cross-currency ratio is an explicit missing metric with a warning, never a silently converted number), period parsing and ordering (`2024`, `2024-Q1`, `2024-01..12`), one deterministic rounding policy documented and pinned | S4, S5, S6 (step 4) | inline | — |
| T6 | Pure ratio calculator (`ratios.go`) with RED table tests: liquidity (current, quick, cash), leverage (debt-to-equity, debt-to-assets), profitability (gross, operating, net margin, ROA, ROE), efficiency (asset turnover); every ratio returns an explicit missing metric (`status:"missing"` with a reason) on zero denominator or absent input, never `NaN`/`Inf`; every metric carries period, currency and source | S1, S5, S6 (step 2), S7 | inline | — |
| T7 | Trends and deterministic findings (`findings.go`): period-over-period deltas and percentages with missing periods explicit; deterministic `risks` and follow-up `questions` derived only from computed metrics, warnings and restatement flags — never from model prose | S2, S5, S6 (step 4) | inline | — |
| T8 | Edge-case fixtures and regression tests (`testdata/` + `*_test.go`): zero denominators, restatements (same period, corrected figures — keep both and flag the restatement), currency changes, missing periods, empty statements; assert every warning code, no crash and no partial output | S5, S6 (step 4), S7 | inline | — |
| T9 | Read-only financial-data ADK tool (`adapters/financial_data.go`): exposes only the validated `FinancialPeriod` and the deterministic calculator's computed metrics as deterministic JSON; read-only by construction (no write functions, no network), input schema constrained to period/metric selectors | S3, S6 (step 3), S8 | explorer (ADK Go v2 tool API) + inline | — |
| T10 | ADK agent layer (`agent.go`): `llmagent` on Gemini (`gemini-flash-latest`, `ADK_MODEL` override), instruction that all arithmetic and values come only from the tool, `OutputSchema` for narrative sections only (summary, per-metric explanation, trend narrative, risk narrative, questions — no numeric fields that could overwrite metrics), one fresh session per run, injectable model handle so the whole layer is tested offline | S1, S3, S6 (step 3), S7, S12 | explorer (ADK Go v2 API in module cache) + inline | — |
| T11 | Report merger and drift guard (`report.go`): merge deterministic metrics with narrative; every conclusion carries period, currency and source; reject a model answer that references an unknown metric, omits a required category, or restates a value; rejection returns no partial report | S1, S3, S6 (step 5), S7 | inline | — |
| T12 | Report export adapters (`export.go`): deterministic JSON and Markdown renderings, fixed ordering, explicit missing values, review-gate notice; golden-file tests pin both formats | S4, S6 (step 5), S8 | inline | — |
| T13 | Human review gate: `reviewRequired` computed deterministically (high-impact conclusions, restatements, missing-data warnings); export/publication only with an explicit human-approval flag, no bypass path; messages and exit codes pinned by tests | S5, S7 | inline | — |
| T14 | CLI (`main.go` + `main_test.go`): input file/stdin, `ADK_MODEL`, export path, approval flag, help text, exit codes (0 success, 1 input/model error, 2 usage, 3 review required), offline missing-credential diagnostic, deterministic ratios + JSON path usable without a model key | S6, S7, S8, S12 | inline | — |
| T15 | Examples and golden report: extend `testdata/statements.json`, add `examples/` inputs and a committed golden report consistent with the deterministic calculator | S5, S7, S8 | inline | — |
| T16 | README rewrite and docs: goal, pipeline, contract documents, flags, exit codes, ratio formulas, warning codes, review gate, verification commands and an honest scope statement (no market/accounting system, no investment advice, observed live-Gemini status); update the stale `ADK Go v2.2.0` mention to the pinned version | S1, S7, S8, S9, S12 | inline | — |
| T17 | CI workflow (`.github/workflows/ci.yml`): `gofmt -l .`, `go vet ./...`, `go build ./...`, `go test ./... -count=1` on push and pull request, toolchain from the `go` directive | S10 | inline | — |
| T18 | Full verification and native assessment: run the full check suite, collect RED/GREEN evidence per task, query the review switch and run native assess over the candidate; independent verifier only if a named high-risk item or assess requires it | S7 (all Done-when) | inline + verifier if required | — |
| T19 | Closure: reconcile the README "Done when" checklist against observed evidence, record every commit in this document, confirm `origin/main` matches HEAD, report live-model status honestly | S7, S10 | inline | — |

## Log

L1 — user request (verbatim): "crea odd para hacer este proyecto de go y adk para mi portafolio como hemos hecho anteriormente , con masxima calidad, con la mayor cantidad de pasos detallado para que no falten elementos ni estructuras"

L2 — user answers (verbatim, in one batch): repo/module "financial-analysis-reporting-go"; license "MIT"; scope "Todo el README (recomendado)"; delivery "con el cli de gh y git crea el propio protecto publico y si en main".

L3 — exploration evidence (2026-12-25): `/home/ghandy/Documents/62-financial-analysis-reporting` holds only `README.md`, `main.go` and `.atl/`. No Git repository at or above the path (`git rev-parse --show-toplevel` fails), so `git init -b main` is required. `go1.26.4` installed, `GOTOOLCHAIN=auto`, `GOMODCACHE=/home/ghandy/go/pkg/mod`. Cached ADK v2 releases with their `go` directives: `v2.2.0` (1.26.5), `v2.4.0`/`v2.5.0`/`v2.6.0` (1.26.6), `v2.9.2` (1.26.10); cached toolchains include `go1.26.7`, `go1.26.9`, `go1.26.11`, `go1.27.4`, so `v2.9.2` resolves offline. `google.golang.org/genai v1.77.0` cached. `gh` authenticated as `GhandyP`; the `GhandyP/financial-analysis-reporting-go` name does not appear in the account's existing repositories.

L4 — design decisions: module `github.com/GhandyP/financial-analysis-reporting-go`; license MIT; ADK Go v2 pinned at `v2.9.2` (go directive `1.26.10`, resolved offline by cached `go1.26.11` via `GOTOOLCHAIN=auto`); README's `v2.2.0` wording is stale and is corrected in T16; legacy case files preserved verbatim under `.legacy-prototype/` as in `call-transcription-go`; root layout follows the S8 tree (`schema.go`, `ratios.go`, `adapters/financial_data.go`, `testdata/statements.json`, `main_test.go`) plus the root files the other specs need (`import.go`, `normalize.go`, `findings.go`, `report.go`, `export.go`, `agent.go`); arithmetic only in Go, the narrative output schema exposes no numeric fields; lesson carried from `call-transcription-go` L11: `git init` inside the case directory mid-session can invalidate the session's Git identity for subagents and native review, so T1 runs first and delegation is only attempted after the repository identity is stable.

L5 — plan evidence: created this feature document (`odd/tasks/financial-analysis-reporting-go.md`, 12 specs, 19 tasks), its Engram mirror under topic `odd/financial-analysis-reporting-go/tasks`, and the visible todo list with the 19 pending tasks. No source change, no commit, no repository creation yet; T1 is the first implementation step.
