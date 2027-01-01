package ui

import (
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/table"
	"charm.land/lipgloss/v2"
)

const (
	directoryColumn = iota
	branchColumn
	statusColumn
)

const horizontalCellPadding = 2

var cursorRowStyle = lipgloss.NewStyle().
	Bold(true).
	Background(lipgloss.Color("236"))

const (
	selectedForeground = "\x1b[38;5;42m"
	resetForeground    = "\x1b[39m"
)

func styleSelectedCell(value string) string {
	if value == "" {
		return ""
	}
	return selectedForeground + value + resetForeground
}

func (m *Model) refreshTable() {
	highlightedPath := m.highlightedPath()
	rows := m.tableRows()
	columns := []table.Column{
		{Title: "Directory"},
		{Title: "Branch"},
		{Title: "Status"},
	}
	fitColumns(columns, rows)
	fitColumnsToWidth(columns, m.contentWidth())

	m.table.SetColumns(columns)
	m.table.SetRows(rows)
	m.table.SetWidth(m.contentWidth())
	m.restoreHighlight(highlightedPath)
	m.layout()
}

func (m Model) tableRows() []table.Row {
	rows := make([]table.Row, 0, len(m.visible))
	for _, index := range m.visible {
		repo := m.repositories[index]
		row := table.Row{
			m.displayDirectory(repo.Path),
			repo.Branch,
			repo.Status,
		}
		if m.isSelected(repo.Path) {
			for i, value := range row {
				row[i] = styleSelectedCell(value)
			}
		}
		rows = append(rows, row)
	}
	return rows
}

func (m Model) displayDirectory(path string) string {
	return strings.ReplaceAll(m.relativeDirectory(path), string(filepath.Separator), " / ")
}

func (m Model) relativeDirectory(path string) string {
	relative, err := filepath.Rel(m.baseDir, path)
	if err != nil {
		return path
	}
	return relative
}

func (m *Model) refreshVisible() {
	query := strings.ToLower(m.filter)
	m.visible = m.visible[:0]
	for index, repo := range m.repositories {
		if strings.Contains(strings.ToLower(m.relativeDirectory(repo.Path)), query) {
			m.visible = append(m.visible, index)
		}
	}
	m.refreshTable()
}

func (m Model) highlightedIndex() (int, bool) {
	cursor := m.table.Cursor()
	if cursor < 0 || cursor >= len(m.visible) {
		return 0, false
	}
	index := m.visible[cursor]
	if index < 0 || index >= len(m.repositories) {
		return 0, false
	}
	return index, true
}

func (m Model) highlightedPath() string {
	index, ok := m.highlightedIndex()
	if !ok {
		return ""
	}
	return m.repositories[index].Path
}

func (m *Model) restoreHighlight(path string) {
	if path == "" {
		return
	}
	for cursor, index := range m.visible {
		if m.repositories[index].Path == path {
			m.table.SetCursor(cursor)
			return
		}
	}
}

func fitColumns(columns []table.Column, rows []table.Row) {
	for i := range columns {
		columns[i].Width = lipgloss.Width(columns[i].Title)

		for _, row := range rows {
			if i < len(row) {
				columns[i].Width = max(columns[i].Width, lipgloss.Width(row[i]))
			}
		}
	}
}

func fitColumnsToWidth(columns []table.Column, available int) {
	total := columnsWidth(columns)
	if total < available && len(columns) > directoryColumn {
		columns[directoryColumn].Width += available - total
		return
	}

	overflow := total - available
	for _, index := range []int{directoryColumn, branchColumn, statusColumn} {
		if index >= len(columns) {
			continue
		}
		reduction := min(overflow, max(0, columns[index].Width-1))
		columns[index].Width -= reduction
		overflow -= reduction
		if overflow == 0 {
			return
		}
	}
}

func columnsWidth(columns []table.Column) int {
	width := 0
	for _, column := range columns {
		width += column.Width + horizontalCellPadding
	}
	return width
}
