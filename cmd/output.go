package cmd

import (
	"encoding/json"
	"os"

	"github.com/olekukonko/tablewriter"
)

// isJSON reports whether -o json was requested.
func isJSON() bool { return flagOutput == "json" }

// printJSON writes v as indented JSON to stdout.
func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// printTable renders a borderless table to stdout.
func printTable(header []string, rows [][]string) {
	t := tablewriter.NewWriter(os.Stdout)
	t.SetHeader(header)
	t.SetAutoWrapText(false)
	t.SetBorder(false)
	t.SetHeaderLine(false)
	t.SetColumnSeparator("")
	t.SetTablePadding("  ")
	t.SetNoWhiteSpace(true)
	t.AppendBulk(rows)
	t.Render()
}
