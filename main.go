// Command financial-analysis-reporting-go computes deterministic financial
// ratios from supplied statements and explains them with a schema-constrained
// Google ADK agent. Arithmetic happens only in Go; the model writes text and
// can never change a computed value. Reports that require human review are
// only published with -approve and a reviewer identity.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"google.golang.org/adk/v2/model"
)

const usageText = `Usage:
  financial-analysis-reporting-go [flags]

Reads one statement document (FinancialPeriod{period, statements} JSON) and
produces a FinancialReport{metrics, trends, risks, questions, sources}.

Flags:
  -input string       input statement document path, or - for stdin (default "-")
  -format string      output format: json or markdown (default "json")
  -export string      output path, or - for stdout (default "-")
  -no-narrative       skip the ADK explanation and emit the deterministic report only
  -approve            publish a report that requires review (requires -reviewer)
  -reviewer string    name or role of the qualified human reviewer
  -model string       Gemini model name; overrides ADK_MODEL (default gemini-flash-latest)

Environment:
  GOOGLE_API_KEY      required for the AI explanation (not needed with -no-narrative)
  ADK_MODEL           default Gemini model name

Exit codes:
  0  report produced
  1  input, model or export error
  2  usage error
  3  report requires qualified human review (rerun with -approve -reviewer)
`

type dependencies struct {
	getenv  func(string) string
	explain func(context.Context, NarratorConfig) (*Narrative, error)
}

func defaultDependencies() dependencies {
	return dependencies{
		getenv:  os.Getenv,
		explain: Explain,
	}
}

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdin, os.Stdout, os.Stderr, defaultDependencies()))
}

func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer, deps dependencies) int {
	fs := flag.NewFlagSet("financial-analysis-reporting-go", flag.ContinueOnError)
	fs.SetOutput(stderr)
	inputPath := fs.String("input", "-", "input statement document path, or - for stdin")
	format := fs.String("format", "json", "output format: json or markdown")
	exportPath := fs.String("export", "-", "output path, or - for stdout")
	noNarrative := fs.Bool("no-narrative", false, "skip the ADK explanation")
	approve := fs.Bool("approve", false, "publish a report that requires review")
	reviewer := fs.String("reviewer", "", "name or role of the qualified human reviewer")
	modelFlag := fs.String("model", "", "Gemini model name; overrides ADK_MODEL")
	for _, arg := range args {
		if arg == "-h" || arg == "-help" || arg == "--help" {
			fmt.Fprint(stdout, usageText)
			return 0
		}
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, usageText)
			return 0
		}
		fmt.Fprintf(stderr, "error: %v\n\n%s", err, usageText)
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "error: unexpected positional arguments: %s\n\n%s", strings.Join(fs.Args(), " "), usageText)
		return 2
	}
	if *format != "json" && *format != "markdown" {
		fmt.Fprintf(stderr, "error: invalid -format %q: expected json or markdown\n", *format)
		return 2
	}
	if *approve && strings.TrimSpace(*reviewer) == "" {
		fmt.Fprintf(stderr, "error: -reviewer is required with -approve\n")
		return 2
	}
	if !*approve && strings.TrimSpace(*reviewer) != "" {
		fmt.Fprintf(stderr, "error: -reviewer requires -approve\n")
		return 2
	}

	doc, err := readInput(*inputPath, stdin)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	normalized, err := Normalize(doc)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	metrics, calcWarnings := Calculate(normalized)
	allWarnings := append(append([]Warning{}, normalized.Warnings...), calcWarnings...)
	trends := BuildTrends(metrics)
	risks, questions := BuildFindings(metrics, trends, allWarnings)
	report := AssembleReport(normalized, metrics, trends, risks, questions, allWarnings)

	if !*noNarrative {
		apiKey := strings.TrimSpace(deps.getenv("GOOGLE_API_KEY"))
		if apiKey == "" {
			fmt.Fprintf(stderr, "error: GOOGLE_API_KEY is required for the AI explanation; rerun with -no-narrative for the deterministic report\n")
			return 1
		}
		modelName := strings.TrimSpace(*modelFlag)
		if modelName == "" {
			modelName = strings.TrimSpace(deps.getenv("ADK_MODEL"))
		}
		if modelName == "" {
			modelName = defaultModelName
		}
		narrative, err := deps.explain(ctx, NarratorConfig{
			ModelName: modelName,
			APIKey:    apiKey,
			Snapshot:  buildSnapshot(normalized, metrics),
			Metrics:   metrics,
			Trends:    trends,
			Risks:     risks,
			Questions: questions,
			Warnings:  allWarnings,
		})
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		report, err = MergeNarrative(report, narrative)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
	}

	report, err = ApplyReviewApproval(report, *approve, *reviewer)
	if err != nil {
		if errors.Is(err, ErrReviewRequired) {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 3
		}
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}

	var rendered []byte
	if *format == "json" {
		rendered, err = RenderJSON(report)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
	} else {
		rendered = []byte(RenderMarkdown(report))
	}
	if err := writeOutput(*exportPath, rendered, stdout); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	return 0
}

func readInput(path string, stdin io.Reader) (StatementDocument, error) {
	if path == "-" {
		return DecodeDocument(stdin)
	}
	return LoadDocument(path)
}

func writeOutput(path string, data []byte, stdout io.Writer) error {
	if path == "-" {
		if _, err := stdout.Write(data); err != nil {
			return fmt.Errorf("write stdout: %w", err)
		}
		return nil
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write export %s: %w", path, err)
	}
	return nil
}

// Ensure the injectable model handle remains part of the narrator contract.
var _ model.LLM
