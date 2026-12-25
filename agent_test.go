package main

import (
	"context"
	"encoding/json"
	"errors"
	"iter"
	"os"
	"strings"
	"testing"

	"google.golang.org/adk/v2/model"
	"google.golang.org/genai"
)

type fakeModel struct {
	name     string
	calls    int
	requests []*model.LLMRequest
	reply    string
	err      error
}

func (f *fakeModel) Name() string { return f.name }

func (f *fakeModel) Capabilities() model.Capabilities {
	return model.Capabilities{AcceptsOutputSchemaAndTools: true}
}

func (f *fakeModel) GenerateContent(_ context.Context, req *model.LLMRequest, _ bool) iter.Seq2[*model.LLMResponse, error] {
	return func(yield func(*model.LLMResponse, error) bool) {
		f.calls++
		f.requests = append(f.requests, req)
		if f.err != nil {
			yield(nil, f.err)
			return
		}
		yield(&model.LLMResponse{
			Content:      genai.NewContentFromText(f.reply, genai.RoleModel),
			FinishReason: genai.FinishReasonStop,
		}, nil)
	}
}

func validNarrativeJSON(t *testing.T, metrics []Metric) string {
	t.Helper()
	narrative := Narrative{
		Summary: "Summary for 2023 and 2024.",
		Trends:  "Trends are computed in Go.",
		Risks:   "No deterministic risks were flagged.",
	}
	for _, m := range metrics {
		narrative.Metrics = append(narrative.Metrics, MetricExplanation{
			MetricID:    m.ID + "@" + m.Period,
			Explanation: "Explanation for " + m.Name + " in " + m.Period + ".",
		})
	}
	raw, err := json.Marshal(narrative)
	if err != nil {
		t.Fatalf("marshal narrative: %v", err)
	}
	return string(raw)
}

func fixtureInputs(t *testing.T) (NormalizedDocument, []Metric, []Trend, []Risk, []Question, []Warning) {
	t.Helper()
	doc, err := LoadDocument("testdata/statements.json")
	if err != nil {
		t.Fatalf("load fixture: %v", err)
	}
	normalized, err := Normalize(doc)
	if err != nil {
		t.Fatalf("normalize fixture: %v", err)
	}
	metrics, calcWarnings := Calculate(normalized)
	allWarnings := append(append([]Warning{}, normalized.Warnings...), calcWarnings...)
	trends := BuildTrends(metrics)
	risks, questions := BuildFindings(metrics, trends, allWarnings)
	return normalized, metrics, trends, risks, questions, allWarnings
}

func TestNarrativeSchemaExposesTextOnly(t *testing.T) {
	schema := NarrativeSchema()
	if schema.Type != genai.TypeObject {
		t.Fatalf("expected object schema, got %v", schema.Type)
	}
	for _, key := range []string{"summary", "metrics", "trends", "risks"} {
		if _, ok := schema.Properties[key]; !ok {
			t.Fatalf("missing schema property %q", key)
		}
	}
	if len(schema.Properties) != 4 {
		t.Fatalf("narrative schema must expose exactly text fields, got %d properties", len(schema.Properties))
	}
	assertNoNumericSchema(t, schema)
}

func assertNoNumericSchema(t *testing.T, schema *genai.Schema) {
	t.Helper()
	if schema == nil {
		return
	}
	if schema.Type == genai.TypeNumber || schema.Type == genai.TypeInteger {
		t.Fatalf("narrative schema must not contain numeric field: %+v", schema)
	}
	for name, prop := range schema.Properties {
		if prop == nil {
			t.Fatalf("nil property %q", name)
		}
		assertNoNumericSchema(t, prop)
	}
	assertNoNumericSchema(t, schema.Items)
}

func TestExplainUsesInjectedModelToolAndSchema(t *testing.T) {
	normalized, metrics, trends, risks, questions, warnings := fixtureInputs(t)
	snapshot := buildSnapshot(normalized, metrics)
	fake := &fakeModel{name: "fake-gemini", reply: validNarrativeJSON(t, metrics)}

	narrative, err := Explain(context.Background(), NarratorConfig{
		Model:       fake,
		ModelName:   "fake-model",
		Snapshot:    snapshot,
		Metrics:     metrics,
		Trends:      trends,
		Risks:       risks,
		Questions:   questions,
		Warnings:    warnings,
	})
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	if fake.calls != 1 {
		t.Fatalf("expected exactly one model call, got %d", fake.calls)
	}
	if narrative == nil || len(narrative.Metrics) != len(metrics) {
		t.Fatalf("expected narrative covering %d metrics, got %+v", len(metrics), narrative)
	}
	req := fake.requests[0]
	if _, ok := req.Tools["read_financial_data"]; !ok {
		t.Fatalf("read-only financial data tool not registered in model request: %v", req.Tools)
	}
	if len(req.Tools) != 1 {
		t.Fatalf("only the read-only data tool may be exposed, got %d tools", len(req.Tools))
	}
	joined := requestText(req)
	if !strings.Contains(joined, "current_ratio") || !strings.Contains(joined, "2024") {
		t.Fatalf("prompt must name metric ids and periods, got %q", joined)
	}
	if !strings.Contains(strings.ToLower(joined), "never") {
		t.Fatalf("instruction must forbid changing values, got %q", joined)
	}
	if req.Config == nil || req.Config.ResponseSchema == nil {
		t.Fatalf("expected response schema on the model request")
	}
	assertNoNumericSchema(t, req.Config.ResponseSchema)
}

func requestText(req *model.LLMRequest) string {
	var builder strings.Builder
	if req.Config != nil && req.Config.SystemInstruction != nil {
		for _, part := range req.Config.SystemInstruction.Parts {
			builder.WriteString(part.Text)
			builder.WriteString("\n")
		}
	}
	for _, content := range req.Contents {
		for _, part := range content.Parts {
			builder.WriteString(part.Text)
			builder.WriteString("\n")
		}
	}
	return builder.String()
}

func TestExplainRequiresAPIKeyWithoutInjectedModel(t *testing.T) {
	_, metrics, trends, risks, questions, warnings := fixtureInputs(t)
	doc, _ := LoadDocument("testdata/statements.json")
	normalized, _ := Normalize(doc)
	_, err := Explain(context.Background(), NarratorConfig{
		ModelName: "gemini-flash-latest",
		Snapshot:  buildSnapshot(normalized, metrics),
		Metrics:   metrics,
		Trends:    trends,
		Risks:     risks,
		Questions: questions,
		Warnings:  warnings,
	})
	if err == nil {
		t.Fatalf("expected missing credential error")
	}
	if !strings.Contains(err.Error(), "GOOGLE_API_KEY") || !strings.Contains(err.Error(), "-no-narrative") {
		t.Fatalf("error must name GOOGLE_API_KEY and the deterministic alternative, got %q", err.Error())
	}
}

func TestExplainPropagatesModelError(t *testing.T) {
	normalized, metrics, trends, risks, questions, warnings := fixtureInputs(t)
	fake := &fakeModel{name: "fake", err: errors.New("model boom")}
	_, err := Explain(context.Background(), NarratorConfig{
		Model:     fake,
		Snapshot:  buildSnapshot(normalized, metrics),
		Metrics:   metrics,
		Trends:    trends,
		Risks:     risks,
		Questions: questions,
		Warnings:  warnings,
	})
	if err == nil || !strings.Contains(err.Error(), "model boom") {
		t.Fatalf("expected propagated model error, got %v", err)
	}
}

func TestExplainRejectsNonJSONNarrative(t *testing.T) {
	normalized, metrics, trends, risks, questions, warnings := fixtureInputs(t)
	fake := &fakeModel{name: "fake", reply: "plain text without JSON"}
	_, err := Explain(context.Background(), NarratorConfig{
		Model:     fake,
		Snapshot:  buildSnapshot(normalized, metrics),
		Metrics:   metrics,
		Trends:    trends,
		Risks:     risks,
		Questions: questions,
		Warnings:  warnings,
	})
	if err == nil || !strings.Contains(err.Error(), "narrative") {
		t.Fatalf("expected narrative parse error, got %v", err)
	}
}

func TestExplainLiveSkippedWithoutKey(t *testing.T) {
	if strings.TrimSpace(os.Getenv("GOOGLE_API_KEY")) == "" {
		t.Skip("GOOGLE_API_KEY is not set; live Gemini round trip not executed")
	}
	normalized, metrics, trends, risks, questions, warnings := fixtureInputs(t)
	narrative, err := Explain(context.Background(), NarratorConfig{
		ModelName: "gemini-flash-latest",
		Snapshot:  buildSnapshot(normalized, metrics),
		Metrics:   metrics,
		Trends:    trends,
		Risks:     risks,
		Questions: questions,
		Warnings:  warnings,
	})
	if err != nil {
		t.Fatalf("live explain: %v", err)
	}
	if narrative == nil || strings.TrimSpace(narrative.Summary) == "" {
		t.Fatalf("live narrative empty: %+v", narrative)
	}
}
