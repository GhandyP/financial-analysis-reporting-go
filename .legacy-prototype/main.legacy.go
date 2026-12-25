package main

import (
	"context"
	"log"
	"os"

	"github.com/GhandyP/adk-go-enterprise-cookbook/internal/adkhelper"
)

func main() {
	if err := adkhelper.Run(
		context.Background(),
		os.Args[1:],
		"case_62_financial_analysis_reporting",
		"A text-only starting point for financial analysis and reporting.",
		"Explain financial metrics and trends from data supplied by the user. Keep calculations and values explicit, distinguish risks from facts, and do not give investment decisions.",
	); err != nil {
		log.Fatal(err)
	}
}
