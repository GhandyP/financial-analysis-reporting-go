package main

import (
	"fmt"
	"math"
)

// ratioDefinition describes one deterministic ratio. Every ratio is a single
// division num/den over canonical statement items so that a zero denominator
// and a missing item are handled in exactly one place.
type ratioDefinition struct {
	ID          string
	Name        string
	Category    string
	Unit        string
	Formula     string
	Inputs      []string
	Numerator   func(in map[string]float64) float64
	Denominator func(in map[string]float64) float64
}

var ratioDefinitions = []ratioDefinition{
	{
		ID: "current_ratio", Name: "Current ratio", Category: "liquidity", Unit: "ratio",
		Formula: "current_assets / current_liabilities",
		Inputs:  []string{ItemCurrentAssets, ItemCurrentLiabilities},
		Numerator: func(in map[string]float64) float64 {
			return in[ItemCurrentAssets]
		},
		Denominator: func(in map[string]float64) float64 {
			return in[ItemCurrentLiabilities]
		},
	},
	{
		ID: "quick_ratio", Name: "Quick ratio", Category: "liquidity", Unit: "ratio",
		Formula: "(current_assets - inventory) / current_liabilities",
		Inputs:  []string{ItemCurrentAssets, ItemInventory, ItemCurrentLiabilities},
		Numerator: func(in map[string]float64) float64 {
			return in[ItemCurrentAssets] - in[ItemInventory]
		},
		Denominator: func(in map[string]float64) float64 {
			return in[ItemCurrentLiabilities]
		},
	},
	{
		ID: "cash_ratio", Name: "Cash ratio", Category: "liquidity", Unit: "ratio",
		Formula: "cash_and_equivalents / current_liabilities",
		Inputs:  []string{ItemCashAndEquivalents, ItemCurrentLiabilities},
		Numerator: func(in map[string]float64) float64 {
			return in[ItemCashAndEquivalents]
		},
		Denominator: func(in map[string]float64) float64 {
			return in[ItemCurrentLiabilities]
		},
	},
	{
		ID: "debt_to_equity", Name: "Debt-to-equity", Category: "leverage", Unit: "ratio",
		Formula: "total_debt / total_equity",
		Inputs:  []string{ItemTotalDebt, ItemTotalEquity},
		Numerator: func(in map[string]float64) float64 {
			return in[ItemTotalDebt]
		},
		Denominator: func(in map[string]float64) float64 {
			return in[ItemTotalEquity]
		},
	},
	{
		ID: "debt_to_assets", Name: "Debt-to-assets", Category: "leverage", Unit: "ratio",
		Formula: "total_debt / total_assets",
		Inputs:  []string{ItemTotalDebt, ItemTotalAssets},
		Numerator: func(in map[string]float64) float64 {
			return in[ItemTotalDebt]
		},
		Denominator: func(in map[string]float64) float64 {
			return in[ItemTotalAssets]
		},
	},
	{
		ID: "gross_margin", Name: "Gross margin", Category: "profitability", Unit: "percent",
		Formula: "(revenue - cost_of_goods_sold) / revenue",
		Inputs:  []string{ItemRevenue, ItemCostOfGoodsSold},
		Numerator: func(in map[string]float64) float64 {
			return in[ItemRevenue] - in[ItemCostOfGoodsSold]
		},
		Denominator: func(in map[string]float64) float64 {
			return in[ItemRevenue]
		},
	},
	{
		ID: "operating_margin", Name: "Operating margin", Category: "profitability", Unit: "percent",
		Formula: "operating_income / revenue",
		Inputs:  []string{ItemOperatingIncome, ItemRevenue},
		Numerator: func(in map[string]float64) float64 {
			return in[ItemOperatingIncome]
		},
		Denominator: func(in map[string]float64) float64 {
			return in[ItemRevenue]
		},
	},
	{
		ID: "net_margin", Name: "Net margin", Category: "profitability", Unit: "percent",
		Formula: "net_income / revenue",
		Inputs:  []string{ItemNetIncome, ItemRevenue},
		Numerator: func(in map[string]float64) float64 {
			return in[ItemNetIncome]
		},
		Denominator: func(in map[string]float64) float64 {
			return in[ItemRevenue]
		},
	},
	{
		ID: "roa", Name: "Return on assets", Category: "profitability", Unit: "percent",
		Formula: "net_income / total_assets",
		Inputs:  []string{ItemNetIncome, ItemTotalAssets},
		Numerator: func(in map[string]float64) float64 {
			return in[ItemNetIncome]
		},
		Denominator: func(in map[string]float64) float64 {
			return in[ItemTotalAssets]
		},
	},
	{
		ID: "roe", Name: "Return on equity", Category: "profitability", Unit: "percent",
		Formula: "net_income / total_equity",
		Inputs:  []string{ItemNetIncome, ItemTotalEquity},
		Numerator: func(in map[string]float64) float64 {
			return in[ItemNetIncome]
		},
		Denominator: func(in map[string]float64) float64 {
			return in[ItemTotalEquity]
		},
	},
	{
		ID: "asset_turnover", Name: "Asset turnover", Category: "efficiency", Unit: "ratio",
		Formula: "revenue / total_assets",
		Inputs:  []string{ItemRevenue, ItemTotalAssets},
		Numerator: func(in map[string]float64) float64 {
			return in[ItemRevenue]
		},
		Denominator: func(in map[string]float64) float64 {
			return in[ItemTotalAssets]
		},
	},
}

// Calculate computes every ratio for every effective period in period order.
// All arithmetic happens here, in Go, outside the model. Missing inputs and
// zero denominators return explicit missing metrics, never NaN or Inf.
func Calculate(doc NormalizedDocument) ([]Metric, []Warning) {
	metrics := []Metric{}
	warnings := []Warning{}
	for _, period := range doc.Periods {
		for _, def := range ratioDefinitions {
			metric, warning := calculateOne(def, period)
			metrics = append(metrics, metric)
			if warning != nil {
				warnings = append(warnings, *warning)
			}
		}
	}
	return metrics, warnings
}

func calculateOne(def ratioDefinition, period NormalizedPeriod) (Metric, *Warning) {
	inputs := append([]string{}, def.Inputs...)
	metric := Metric{
		ID:       def.ID,
		Name:     def.Name,
		Category: def.Category,
		Period:   period.Period,
		Currency: period.Currency,
		Unit:     def.Unit,
		Formula:  def.Formula,
		Inputs:   inputs,
		Sources:  periodInputSources(def.Inputs, period),
		Status:   MetricStatusMissing,
	}
	if len(metric.Sources) == 0 {
		metric.Sources = append([]string{}, period.SourceIDs...)
	}
	for _, item := range def.Inputs {
		if _, ok := period.Items[item]; !ok {
			metric.Reason = "missing_item"
			return metric, &Warning{
				Code:   WarningMissingItem,
				Period: period.Period,
				Message: fmt.Sprintf("metric %s in %s unavailable: missing item %s",
					def.ID, period.Period, item),
			}
		}
	}
	denominator := def.Denominator(period.Items)
	if denominator == 0 {
		metric.Reason = "zero_denominator"
		return metric, &Warning{
			Code:    WarningZeroDenominator,
			Period:  period.Period,
			Message: fmt.Sprintf("metric %s in %s unavailable: denominator is zero", def.ID, period.Period),
		}
	}
	value := def.Numerator(period.Items) / denominator
	if def.Unit == "percent" {
		value = roundTo(value*100, 2)
	} else {
		value = roundTo(value, 4)
	}
	metric.Value = &value
	metric.Status = MetricStatusOK
	return metric, nil
}

func periodInputSources(inputs []string, period NormalizedPeriod) []string {
	sources := []string{}
	seen := map[string]bool{}
	for _, item := range inputs {
		source, ok := period.ItemSource[item]
		if !ok || seen[source] {
			continue
		}
		seen[source] = true
		sources = append(sources, source)
	}
	return sources
}

func roundTo(value float64, places int) float64 {
	factor := math.Pow10(places)
	return math.Round(value*factor) / factor
}
