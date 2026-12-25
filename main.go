// Command financial-analysis-reporting-go computes deterministic financial
// ratios from supplied statements and explains them with a schema-constrained
// Google ADK agent. The CLI is finalised in a later work unit of the ODD plan
// (odd/tasks/financial-analysis-reporting-go.md, T14).
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "financial-analysis-reporting-go: module bootstrap; CLI lands in T14")
	os.Exit(2)
}
