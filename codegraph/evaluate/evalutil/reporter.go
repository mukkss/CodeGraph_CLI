package evalutil

import (
	"fmt"
	"strings"
)

// MarkdownTable generates a markdown table from headers and rows.
func MarkdownTable(headers []string, rows [][]string) string {
	if len(headers) == 0 {
		return ""
	}

	var sb strings.Builder

	// Header
	sb.WriteString("| " + strings.Join(headers, " | ") + " |\n")

	// Separator
	seps := make([]string, len(headers))
	for i := range seps {
		seps[i] = "---"
	}
	sb.WriteString("| " + strings.Join(seps, " | ") + " |\n")

	// Rows
	for _, row := range rows {
		sb.WriteString("| " + strings.Join(row, " | ") + " |\n")
	}

	return sb.String()
}

// ResultRow is a helper to build a row of strings from various types.
func ResultRow(items ...interface{}) []string {
	row := make([]string, len(items))
	for i, item := range items {
		row[i] = fmt.Sprintf("%v", item)
	}
	return row
}
