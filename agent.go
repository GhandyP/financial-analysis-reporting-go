package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/GhandyP/financial-analysis-reporting-go/adapters"
	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/model/gemini"
	"google.golang.org/adk/v2/runner"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/genai"
)

const (
	appName          = "financial_analysis_reporting"
	agentName        = "financial_narrator"
	defaultModelName = "gemini-flash-latest"
	dataToolName     = "read_financial_data"
)

// MetricKey is the unique narrative key of one metric: "<id>@<period>".
func MetricKey(m Metric) string {
	return m.ID + "@" + m.Period
}

// NarrativeSchema is the OutputSchema for the explanation agent. Every field
// is text or an array of text: no numeric field exists that could overwrite a
// metric computed in Go.
func NarrativeSchema() *genai.Schema {
	return &genai.Schema{
		Type:        genai.TypeObject,
		Description: "Text-only narrative explaining deterministic financial metrics. Never restate numbers differently from the read-only financial data tool.",
		Properties: map[string]*genai.Schema{
			"summary": {
				Type:        genai.TypeString,
				Description: "Short factual summary of the supplied periods, currencies and metric coverage.",
			},
			"metrics": {
				Type:        genai.TypeArray,
				Description: "One explanation per metric key in the form <metricId>@<period>.",
				Items: &genai.Schema{
					Type: genai.TypeObject,
					Properties: map[string]*genai.Schema{
						"metricId": {
							Type:        genai.TypeString,
							Description: "Metric key <metricId>@<period> exactly as listed in the prompt.",
						},
						"explanation": {
							Type:        genai.TypeString,
							Description: "Plain-language explanation of the metric for that period, naming period and currency.",
						},
					},
					Required: []string{"metricId", "explanation"},
				},
			},
			"trends": {
				Type:        genai.TypeString,
				Description: "Narrative of the deterministic period-over-period trends only; state missing values explicitly.",
			},
			"risks": {
				Type:        genai.TypeString,
				Description: "Narrative of the deterministic risks and warnings, distinguishing facts from risks.",
			},
		},
		Required: []string{"summary", "metrics", "trends", "risks"},
	}
}

func agentInstruction() string {
	return "You explain financial ratios that were computed deterministically in Go. " +
		"Call the read_financial_data tool before writing and treat it as the only source of figures. " +
		"Never calculate, round, correct or invent a number, and never change a computed metric value. " +
		"Name the period and currency for every statement. State missing values explicitly as unavailable. " +
		"Distinguish facts from risks and never give investment advice or decisions. " +
		"Answer only with the JSON object required by the output schema."
}

// NarratorConfig configures the explanation agent. Model is injected in tests
// so the whole layer runs offline; nil Model creates the Gemini model.
type NarratorConfig struct {
	Model     model.LLM
	ModelName string
	APIKey    string
	Snapshot  adapters.Snapshot
	Metrics   []Metric
	Trends    []Trend
	Risks     []Risk
	Questions []Question
	Warnings  []Warning
}

// NewNarratorAgent builds the ADK agent with the read-only data tool and the
// text-only output schema.
func NewNarratorAgent(ctx context.Context, cfg NarratorConfig) (agent.Agent, error) {
	modelHandle := cfg.Model
	if modelHandle == nil {
		modelName := cfg.ModelName
		if strings.TrimSpace(modelName) == "" {
			modelName = defaultModelName
		}
		if strings.TrimSpace(cfg.APIKey) == "" {
			return nil, errors.New("GOOGLE_API_KEY is required for the AI explanation; rerun with -no-narrative for the deterministic report")
		}
		created, err := gemini.NewModel(ctx, modelName, &genai.ClientConfig{APIKey: cfg.APIKey})
		if err != nil {
			return nil, fmt.Errorf("create gemini model: %w", err)
		}
		modelHandle = created
	}
	dataTool, err := adapters.NewReadOnlyDataTool(cfg.Snapshot)
	if err != nil {
		return nil, fmt.Errorf("create read-only data tool: %w", err)
	}
	created, err := llmagent.New(llmagent.Config{
		Name:         agentName,
		Description:  "Explains deterministic financial ratios without changing their values.",
		Model:        modelHandle,
		Instruction:  agentInstruction(),
		Tools:        []tool.Tool{dataTool},
		OutputSchema: NarrativeSchema(),
	})
	if err != nil {
		return nil, fmt.Errorf("create narrator agent: %w", err)
	}
	return created, nil
}

// Explain runs one fresh session against the explanation agent and parses the
// structured narrative. The runner keeps its session store in memory per call,
// so one report never leaks into the next prompt.
func Explain(ctx context.Context, cfg NarratorConfig) (*Narrative, error) {
	narrator, err := NewNarratorAgent(ctx, cfg)
	if err != nil {
		return nil, err
	}
	run, err := runner.NewInMemory(appName, narrator)
	if err != nil {
		return nil, fmt.Errorf("create runner: %w", err)
	}
	message := genai.NewContentFromText(buildNarrativePrompt(cfg), genai.RoleUser)
	finalText := ""
	var output any
	for event, runErr := range run.Run(ctx, "user", "run", message, agent.RunConfig{}) {
		if runErr != nil {
			return nil, fmt.Errorf("agent run: %w", runErr)
		}
		if event == nil {
			continue
		}
		if event.Output != nil {
			output = event.Output
		}
		if event.IsFinalResponse() && event.Content != nil {
			for _, part := range event.Content.Parts {
				if part != nil && part.Text != "" {
					finalText += part.Text
				}
			}
		}
	}
	return parseNarrative(output, finalText)
}

func parseNarrative(output any, finalText string) (*Narrative, error) {
	candidates := []string{}
	if strings.TrimSpace(finalText) != "" {
		candidates = append(candidates, finalText)
	}
	if text, ok := output.(string); ok && strings.TrimSpace(text) != "" {
		candidates = append(candidates, text)
	}
	if output != nil && strings.TrimSpace(finalText) == "" {
		if raw, err := json.Marshal(output); err == nil {
			candidates = append(candidates, string(raw))
		}
	}
	if len(candidates) == 0 {
		return nil, errors.New("model returned no narrative JSON")
	}
	var lastErr error
	for _, candidate := range candidates {
		var narrative Narrative
		if err := json.Unmarshal([]byte(stripCodeFence(candidate)), &narrative); err == nil {
			if narrative.Metrics == nil {
				narrative.Metrics = []MetricExplanation{}
			}
			return &narrative, nil
		} else {
			lastErr = err
		}
	}
	return nil, fmt.Errorf("decode narrative JSON: %w", lastErr)
}

func stripCodeFence(text string) string {
	trimmed := strings.TrimSpace(text)
	if !strings.HasPrefix(trimmed, "```") {
		return trimmed
	}
	if idx := strings.Index(trimmed, "\n"); idx >= 0 {
		trimmed = trimmed[idx+1:]
	} else {
		return ""
	}
	trimmed = strings.TrimSpace(trimmed)
	return strings.TrimSpace(strings.TrimSuffix(trimmed, "```"))
}

func buildNarrativePrompt(cfg NarratorConfig) string {
	var builder strings.Builder
	builder.WriteString("Write the narrative for a deterministic financial report.\n\n")
	builder.WriteString("Use the read_financial_data tool to read the validated periods and metrics computed in Go. ")
	builder.WriteString("Call it before writing; it is the only source of figures.\n\n")
	builder.WriteString("Cover every metric key exactly once in \"metrics\" using the key format <metricId>@<period>:\n")
	for _, m := range cfg.Metrics {
		status := m.Status
		if m.Status == MetricStatusMissing && m.Reason != "" {
			status += " (" + m.Reason + ")"
		}
		fmt.Fprintf(&builder, "- %s [%s, %s, %s]\n", MetricKey(m), m.Category, m.Unit, status)
	}
	builder.WriteString("\nRules:\n")
	builder.WriteString("- Never calculate, round or change a number. Quote figures exactly as read_financial_data returns them and report missing values as unavailable.\n")
	builder.WriteString("- Every statement must name the period and the currency it refers to.\n")
	builder.WriteString("- \"trends\" must describe only the deterministic trend directions and state missing values explicitly.\n")
	builder.WriteString("- \"risks\" must describe only the deterministic risks and warnings.\n")
	builder.WriteString("- Do not give investment advice or decisions.\n")
	builder.WriteString("- Return only the JSON object required by the output schema: summary, metrics, trends, risks.\n")
	return builder.String()
}

// buildSnapshot converts the deterministic Go result to the read-only view
// served by the ADK data tool.
func buildSnapshot(normalized NormalizedDocument, metrics []Metric) adapters.Snapshot {
	snapshot := adapters.Snapshot{
		Periods: make([]adapters.PeriodView, 0, len(normalized.Periods)),
		Metrics: make([]adapters.MetricView, 0, len(metrics)),
	}
	for _, p := range normalized.Periods {
		snapshot.Periods = append(snapshot.Periods, adapters.PeriodView{Period: p.Period, Currency: p.Currency})
	}
	for _, m := range metrics {
		view := adapters.MetricView{
			ID:       m.ID,
			Name:     m.Name,
			Category: m.Category,
			Period:   m.Period,
			Currency: m.Currency,
			Unit:     m.Unit,
			Formula:  m.Formula,
			Status:   m.Status,
			Reason:   m.Reason,
		}
		if m.Value != nil {
			value := *m.Value
			view.Value = &value
		}
		snapshot.Metrics = append(snapshot.Metrics, view)
	}
	return snapshot
}
