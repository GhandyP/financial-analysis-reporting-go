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
| T1 | Bootstrap public repo: `git init -b main` in the case directory; MIT `LICENSE`; `.gitignore` (Go build artifacts, `.env`, coverage files); archive the case-62 `README.md` and prototype `main.go` verbatim under `.legacy-prototype/`; `gh repo create GhandyP/financial-analysis-reporting-go --public --source=. --remote=origin --push` on `main`; add repo topics (`go`, `google-adk`, `gemini`, `ai-agents`, `finance`) | S10, S11 | inline | `813eed2` |
| T2 | Standalone Go module `github.com/GhandyP/financial-analysis-reporting-go`: own `go.mod`/`go.sum`, ADK Go v2 pinned to the cache-verified `v2.9.2` (go directive `1.26.10`, resolved offline by cached toolchain `go1.26.11` via `GOTOOLCHAIN=auto`, see L4), rewrite `main.go` off the unbuildable private `internal/adkhelper`, keep `.legacy-prototype/` out of the build (dot directory ignored by the Go tool) | S9, S10, S11 | inline | `813eed2` |
| T3 | Contract types, JSON tags and validation in `schema.go` with RED tests: `FinancialPeriod{period, statements}`, statement line items, `Metric` (id, name, value, unit/currency, period, formula, source ref, status), `Trend`, `Risk`, `Question`, `Source`, `FinancialReport{metrics, trends, risks, questions, sources}`; reject missing period, missing currency, unknown statement kind and non-finite numbers; every exported slice marshals as `[]`, never `null` | S2, S6 (step 1), S7 | inline | `7bf8365` |
| T4 | Statement import adapter (`import.go`) and `testdata/statements.json`: strict JSON decode (`DisallowUnknownFields`), multi-statement and multi-period documents, validation through T3, deterministic ordering; table tests for valid and rejected documents | S4, S6 (step 1), S8 | inline | `eb14d51` |
| T5 | Currency and period normalizer (`normalize.go`): functional-currency tagging per statement, no implicit FX conversion (a cross-currency ratio is an explicit missing metric with a warning, never a silently converted number), period parsing and ordering (`2024`, `2024-Q1`, `2024-01..12`), one deterministic rounding policy documented and pinned | S4, S5, S6 (step 4) | inline | `eb14d51` |
| T6 | Pure ratio calculator (`ratios.go`) with RED table tests: liquidity (current, quick, cash), leverage (debt-to-equity, debt-to-assets), profitability (gross, operating, net margin, ROA, ROE), efficiency (asset turnover); every ratio returns an explicit missing metric (`status:"missing"` with a reason) on zero denominator or absent input, never `NaN`/`Inf`; every metric carries period, currency and source | S1, S5, S6 (step 2), S7 | inline | `ae7a908` |
| T7 | Trends and deterministic findings (`findings.go`): period-over-period deltas and percentages with missing periods explicit; deterministic `risks` and follow-up `questions` derived only from computed metrics, warnings and restatement flags — never from model prose | S2, S5, S6 (step 4) | inline | `f2cf6ca` |
| T8 | Edge-case fixtures and regression tests (`testdata/` + `*_test.go`): zero denominators, restatements (same period, corrected figures — keep both and flag the restatement), currency changes, missing periods, empty statements; assert every warning code, no crash and no partial output | S5, S6 (step 4), S7 | inline | `f2cf6ca` |
| T9 | Read-only financial-data ADK tool (`adapters/financial_data.go`): exposes only the validated `FinancialPeriod` and the deterministic calculator's computed metrics as deterministic JSON; read-only by construction (no write functions, no network), input schema constrained to period/metric selectors | S3, S6 (step 3), S8 | inline | `b6a0235` |
| T10 | ADK agent layer (`agent.go`): `llmagent` on Gemini (`gemini-flash-latest`, `ADK_MODEL` override), instruction that all arithmetic and values come only from the tool, `OutputSchema` for narrative sections only (summary, per-metric explanation, trend narrative, risk narrative, questions — no numeric fields that could overwrite metrics), one fresh session per run, injectable model handle so the whole layer is tested offline | S1, S3, S6 (step 3), S7, S12 | inline | `ca2f096` |
| T11 | Report merger and drift guard (`report.go`): merge deterministic metrics with narrative; every conclusion carries period, currency and source; reject a model answer that references an unknown metric, omits a required category, or restates a value; rejection returns no partial report | S1, S3, S6 (step 5), S7 | inline | `8cb83ea` |
| T12 | Report export adapters (`export.go`): deterministic JSON and Markdown renderings, fixed ordering, explicit missing values, review-gate notice; golden-file tests pin both formats | S4, S6 (step 5), S8 | inline | `d2500e9` |
| T13 | Human review gate: `reviewRequired` computed deterministically (high-impact conclusions, restatements, missing-data warnings); export/publication only with an explicit human-approval flag, no bypass path; messages and exit codes pinned by tests | S5, S7 | inline | `8cb83ea` |
| T14 | CLI (`main.go` + `main_test.go`): input file/stdin, `ADK_MODEL`, export path, approval flag, help text, exit codes (0 success, 1 input/model error, 2 usage, 3 review required), offline missing-credential diagnostic, deterministic ratios + JSON path usable without a model key | S6, S7, S8, S12 | inline | `880109a` |
| T15 | Examples and golden report: extend `testdata/statements.json`, add `examples/` inputs and a committed golden report consistent with the deterministic calculator | S5, S7, S8 | inline | `880109a` |
| T16 | README rewrite and docs: goal, pipeline, contract documents, flags, exit codes, ratio formulas, warning codes, review gate, verification commands and an honest scope statement (no market/accounting system, no investment advice, observed live-Gemini status); update the stale `ADK Go v2.2.0` mention to the pinned version | S1, S7, S8, S9, S12 | inline | `754a337` |
| T17 | CI workflow (`.github/workflows/ci.yml`): `gofmt -l .`, `go vet ./...`, `go build ./...`, `go test ./... -count=1` on push and pull request, toolchain from the `go` directive | S10 | inline | `754a337` |
| T18 | Full verification and native assessment: run the full check suite, collect RED/GREEN evidence per task, query the review switch and run native assess over the candidate; independent verifier only if a named high-risk item or assess requires it | S7 (all Done-when) | inline + verifier if required | `—` (evidence in L17-L19) |
| T19 | Closure: reconcile the README "Done when" checklist against observed evidence, record every commit in this document, confirm `origin/main` matches HEAD, report live-model status honestly | S7, S10 | inline | closure commit |

## Log

L1 — user request (verbatim): "crea odd para hacer este proyecto de go y adk para mi portafolio como hemos hecho anteriormente , con masxima calidad, con la mayor cantidad de pasos detallado para que no falten elementos ni estructuras"

L2 — user answers (verbatim, in one batch): repo/module "financial-analysis-reporting-go"; license "MIT"; scope "Todo el README (recomendado)"; delivery "con el cli de gh y git crea el propio protecto publico y si en main".

L3 — exploration evidence (2026-12-25): `/home/ghandy/Documents/62-financial-analysis-reporting` holds only `README.md`, `main.go` and `.atl/`. No Git repository at or above the path (`git rev-parse --show-toplevel` fails), so `git init -b main` is required. `go1.26.4` installed, `GOTOOLCHAIN=auto`, `GOMODCACHE=/home/ghandy/go/pkg/mod`. Cached ADK v2 releases with their `go` directives: `v2.2.0` (1.26.5), `v2.4.0`/`v2.5.0`/`v2.6.0` (1.26.6), `v2.9.2` (1.26.10); cached toolchains include `go1.26.7`, `go1.26.9`, `go1.26.11`, `go1.27.4`, so `v2.9.2` resolves offline. `google.golang.org/genai v1.77.0` cached. `gh` authenticated as `GhandyP`; the `GhandyP/financial-analysis-reporting-go` name does not appear in the account's existing repositories.

L4 — design decisions: module `github.com/GhandyP/financial-analysis-reporting-go`; license MIT; ADK Go v2 pinned at `v2.9.2` (go directive `1.26.10`, resolved offline by cached `go1.26.11` via `GOTOOLCHAIN=auto`); README's `v2.2.0` wording is stale and is corrected in T16; legacy case files preserved verbatim under `.legacy-prototype/` as in `call-transcription-go`; root layout follows the S8 tree (`schema.go`, `ratios.go`, `adapters/financial_data.go`, `testdata/statements.json`, `main_test.go`) plus the root files the other specs need (`import.go`, `normalize.go`, `findings.go`, `report.go`, `export.go`, `agent.go`); arithmetic only in Go, the narrative output schema exposes no numeric fields; lesson carried from `call-transcription-go` L11: `git init` inside the case directory mid-session can invalidate the session's Git identity for subagents and native review, so T1 runs first and delegation is only attempted after the repository identity is stable.

L5 — plan evidence: created this feature document (`odd/tasks/financial-analysis-reporting-go.md`, 12 specs, 19 tasks), its Engram mirror under topic `odd/financial-analysis-reporting-go/tasks`, and the visible todo list with the 19 pending tasks. No source change, no commit, no repository creation yet; T1 is the first implementation step.

L6 — evidence (T1, T2): `git init -b main` in `/home/ghandy/Documents/62-financial-analysis-reporting`; MIT `LICENSE` (2026, GhandyP); `.gitignore` covering Go artifacts, `.env*` files, `.atl/`; legacy case files preserved verbatim under `.legacy-prototype/README.legacy.md` and `.legacy-prototype/main.legacy.go`; `go.mod` with module `github.com/GhandyP/financial-analysis-reporting-go`, `go 1.26.10`, `google.golang.org/adk/v2 v2.9.2`; compiling stub `main.go`. Commit `813eed2` pushed to public repo `GhandyP/financial-analysis-reporting-go` created with `gh repo create ... --public --source=. --remote=origin --push`; topics `go`, `google-adk`, `gemini`, `ai-agents`, `finance` added. `gh repo view` reports `visibility: PUBLIC`, `defaultBranchRef: main`, URL https://github.com/GhandyP/financial-analysis-reporting-go.

L7 — evidence (T3): RED observed as `./schema_test.go:22:13: undefined: KindBalanceSheet ... [build failed]`. After `schema.go`, `go test ./...` answered `ok`. `gofmt -l .` flagged `schema.go` (alignment); formatted before commit `7bf8365` (`feat(contract): define statement and report contract with validation`), pushed.

L8 — evidence (T4, T5): RED observed as `./normalize_test.go:79:16: undefined: WarningRestatement ... [build failed]`. After `import.go`, `normalize.go` and `testdata/statements.json`, the suite answered `ok` (fixture has 2 periods and zero warnings). Commit `eb14d51` (`feat(domain): import statements and normalize currency and periods`), pushed.

L9 — evidence (T6): RED observed as `./ratios_test.go:120:23: undefined: Calculate [build failed]`. First GREEN attempt failed only because my own zero-denominator fixture omitted `inventory` and `cash_and_equivalents`, so `quick_ratio` reported `missing_item` instead of `zero_denominator`; the fixture was corrected (not the code) and the whole suite answered `ok`. Commit `ae7a908` (`feat(ratios): compute deterministic ratios with explicit missing results`), pushed.

L10 — evidence (T7, T8): RED observed as `./findings_test.go:23:22: undefined: BuildFindings [build failed]`. A typo `*from.Value*100` produced a `/*` comment that broke compilation and was fixed to `(*from.Value)*100`. Edge fixtures added: `zero_denominator.json`, `restatement.json`, `currency_change.json`, `missing_periods.json`, `missing_items.json`; all subtests pass, including determinism and no `NaN`/`Inf` in serialized metrics. Commit `f2cf6ca` (`feat(findings): derive trends, risks and questions deterministically`), pushed.

L11 — evidence (T9): RED observed as `./adapters/financial_data_test.go:45:42: undefined: ReadRequest [build failed]`. `go mod tidy` initially stripped the ADK requirement because no imports existed; `go get google.golang.org/adk/v2@v2.9.2` then `go mod tidy` restored it with `genai v1.77.0`. The first foreground `go test ./adapters` exceeded the 300-second command timeout while compiling the ADK dependency tree (recorded as a timeout, not a pass); the same check then finished in 9.4s with `ok .../adapters`. Commit `b6a0235` (`feat(adk-tool): expose read-only financial data snapshot as ADK tool`), pushed.

L12 — evidence (T10): RED observed as `./agent_test.go:200:12: undefined: Explain [build failed]`. After `agent.go` plus `go mod tidy`, the offline agent tests answered `ok`: the fake injected model proves exactly one model call, exactly one exposed tool (`read_financial_data`), presence of the response schema with no numeric fields, prompt naming metric keys and periods; model errors propagate; non-JSON narrative rejected; missing credential error names `GOOGLE_API_KEY` and `-no-narrative`. `TestExplainLiveSkippedWithoutKey` skipped because `GOOGLE_API_KEY` is unset. Commit `ca2f096` (`feat(agent): add schema-constrained ADK narrator over deterministic metrics`), pushed.

L13 — evidence (T11, T13): RED observed as `./report_test.go:150:6: undefined: ErrMissingCategory [build failed]`. First GREEN run failed `TestMergeNarrativeRejectsDrift/empty_risks` because the code only required the `risks` section when the report had risks; the rule was corrected to always require all four narrative categories (summary, metrics, trends, risks) and the suite answered `ok`. Commit `8cb83ea` (`feat(report): merge narrative with drift guard and human review gate`), pushed.

L14 — evidence (T12, T15): RED observed as `./export_test.go:92:19: undefined: RenderJSON ... [build failed]`. After `export.go`, `UPDATE_GOLDEN=1` generated `testdata/golden_report.json` (11,952 bytes), `testdata/golden_report.md` (4,059 bytes), `examples/report.json` and `examples/report.md`; normal run compares byte-for-byte and everything passed. Commit `d2500e9` (`feat(export): render deterministic JSON and Markdown reports with goldens`), pushed.

L15 — evidence (T14, T15): RED observed as undefined symbols for `run`, `dependencies` and `NarratorConfig`. One tooling race (a write and `gofmt` issued together) produced `main.go:1:1: expected 'package', found 'EOF'`; rerunning after the write completed formatted and passed. CLI tests pin: file/stdin input, deterministic JSON/Markdown, export to file without stdout, review gate exit 3 with no output and no file created, approval with reviewer recorded, usage errors exit 2, input/JSON errors exit 1, missing credential exit 1 naming `GOOGLE_API_KEY` and `-no-narrative`, injected narrative path with `ADK_MODEL`, drift rejection exit 1, help exit 0. A compiled binary (`/tmp/far-go`) verified exit 0 export, exit 3 for `missing_items.json`, and help printing only to stdout. Commit `880109a` (`feat(cli): add deterministic and narrated CLI with review-gated export`), pushed.

L16 — evidence (T16, T17): README rewritten with contract documents, ratio table, warning codes, review gate, flags, exit codes, layout, verification commands and honest scope statement; `.github/workflows/ci.yml` added with `actions/checkout@v7`, `actions/setup-go@v7` (`go-version-file: go.mod`), `gofmt`, `go vet`, `go build`, `go test ./... -count=1`. Commit `754a337` (`docs: document contract, ratios, flags, review gate and CI checks`), pushed.

L17 — verification evidence (T18): `GOOGLE_API_KEY` is unset in this environment. `gofmt -l .` printed nothing; `go vet ./...` exited 0; `go build ./...` exited 0; `go test ./... -count=1` passed both packages: 51 top-level `--- PASS` lines, 1 `--- SKIP` (`TestExplainLiveSkippedWithoutKey`), 0 `--- FAIL`. The tree has 20 Go files (3,738 lines including tests). The earlier 300-second compile timeout at L11 stays recorded as a timed-out attempt, not erased.

L18 — remote CI evidence (T17): GitHub Actions run `51813459350` on `main` at `754a337cab72a11b05f931f074dc9d8f06a4b66f` finished `status=completed`, `conclusion=success` (https://github.com/GhandyP/financial-analysis-reporting-go/actions/runs/51813459350). The clean runner did not share this machine's module cache, so format, vet, build and tests are independently confirmed there.

L19 — native assessment and stopped review (T18): `gentle-ai review mode status` reads `receipt-driven development: on (decided by global)`. `gentle_review assess` over `baseRef=813eed20de55521c4b62bce7c1933fe969318986`, `committedOnly=true` returned `risk: medium`, `nativeRisk: high` (reason `shell_source` on `.github/workflows/ci.yml`), `reviewDue: true` (`high_risk`), 35 changed paths, 5,869 changed lines, writer profile `large`, plan `writerSelfVerification: true`, `independentVerifier: false` (no Task Size high-risk escalation). `gentle_review_run` was then blocked (`base-ref-unresolvable`) for the abbreviated `813eed2`; inspect with the full SHA returned `action: start`, target `sha256:9e850ae65e0a1548320ba7de2e182905f4e1074ea98d0fc1bd3a190220471fe5`, lineage `review-44a3a38ea2fa8dea`. Direct `gentle_review start` returned the provider stop `lens_context_budget_exceeded`: the candidate's complete reviewer evidence exceeds the native lens context budget; `mutation_outcome: none`, no review authority created, `next_action: stop`, and the cause states the exact candidate cannot succeed and must be split into smaller reviewable commits. That reason code is terminal for this candidate; nothing exists to acknowledge or abandon, and no further native review was started.

L20 — closure and honest gaps (T19): the README "Done when" items map to observed evidence — every metric matches the deterministic calculator (table tests and golden reports), period/currency/source are present on every metric and rendered in JSON/Markdown, edge-case fixtures pass without crashes, and publication of a review-required report is blocked (exit 3) until `-approve -reviewer`. Gaps that stay open and are reported, not hidden: the live Gemini round trip was never executed (`GOOGLE_API_KEY` unset, test skipped); the native reviewer produced no verdict because the review stopped with `lens_context_budget_exceeded` (candidate too large for one review; would need smaller commit-scoped candidates in a fresh session); no independent verifier ran because the assess plan did not require one. All 11 source commits plus this closure commit are on `main` at `origin/main`; no PR opened.
