package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/kamilch1k/migrationsafe/internal/rules"
)

func main() {
	path := flag.String("path", "samples/risky", "migration file or directory to scan")
	format := flag.String("format", "text", "output format: text or json")
	failOnWarnings := flag.Bool("fail-on-warnings", false, "exit with code 2 when warnings are found")
	flag.Parse()

	report, err := rules.AnalyzePath(*path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	switch *format {
	case "text":
		fmt.Print(rules.WriteText(report))
	case "json":
		payload, err := rules.WriteJSON(report)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(payload))
	default:
		fmt.Fprintf(os.Stderr, "error: unsupported format %q\n", *format)
		os.Exit(1)
	}

	if report.Errors > 0 || (*failOnWarnings && report.Warnings > 0) {
		os.Exit(2)
	}
}
