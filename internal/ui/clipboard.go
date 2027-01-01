package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
)

func (m Model) copyDirectory() (Model, tea.Cmd) {
	index, ok := m.highlightedIndex()
	if !ok {
		cmd := m.showMessage("There is no directory to copy.")
		m.layout()
		return m, cmd
	}

	directory := m.relativeDirectory(m.repositories[index].Path)
	var cmd tea.Cmd
	if err := m.writeClipboard(directory); err != nil {
		cmd = m.showMessage(fmt.Sprintf("Copy failed: %v", err))
	} else {
		cmd = m.showMessage(fmt.Sprintf("Copied %s to clipboard.", directory))
	}
	m.layout()
	return m, cmd
}
