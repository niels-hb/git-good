package ui

import (
	"testing"

	"charm.land/bubbles/v2/table"
	"charm.land/lipgloss/v2"
)

func TestFitColumns(t *testing.T) {
	columns := []table.Column{
		{Title: "Directory"},
		{Title: "Branch"},
		{Title: "Status"},
	}
	rows := []table.Row{
		{"/repo/one", "main", "!"},
		{"/repo/日本語", "feature/long-branch", "=$✘»!+?⇕"},
		{"short"},
	}

	fitColumns(columns, rows)

	want := []int{
		lipgloss.Width("/repo/日本語"),
		lipgloss.Width("feature/long-branch"),
		lipgloss.Width("=$✘»!+?⇕"),
	}
	for i, column := range columns {
		if column.Width != want[i] {
			t.Errorf("column %d width = %d, want %d", i, column.Width, want[i])
		}
	}
}
