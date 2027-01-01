package ui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/niels-hb/git-good/internal/repository"
)

type statusLoadedMsg struct {
	generation uint64
	index      int
	entries    []repository.FileStatus
	err        error
}

func (m Model) openStatusDialog() (Model, tea.Cmd) {
	if m.operationRunning || m.branchSwitching {
		cmd := m.showMessage("Wait for the current repository operation to finish.")
		m.layout()
		return m, cmd
	}
	index, ok := m.highlightedIndex()
	if !ok {
		cmd := m.showMessage("There is no repository selected.")
		m.layout()
		return m, cmd
	}

	m.statusGeneration++
	generation := m.statusGeneration
	m.statusDialog = true
	m.statusRepo = index
	m.statusEntries = nil
	m.statusLoading = true
	m.statusErr = nil
	m.statusOffset = 0
	m.statusWarning = ""
	if len(m.selected) > 1 {
		m.statusWarning = "Multiple repositories selected; showing only the highlighted repository."
	}

	path := m.repositories[index].Path
	load := m.loadFileStatuses
	return m, func() tea.Msg {
		entries, err := load(path)
		return statusLoadedMsg{generation: generation, index: index, entries: entries, err: err}
	}
}

func (m Model) updateStatusLoaded(msg statusLoadedMsg) Model {
	if !m.statusDialog || msg.generation != m.statusGeneration || msg.index != m.statusRepo {
		return m
	}
	m.statusLoading = false
	m.statusEntries = msg.entries
	m.statusErr = msg.err
	m.statusOffset = 0
	return m
}

func (m Model) updateStatusDialog(msg tea.KeyPressMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "s":
		m.closeStatusDialog()
	case "up", "k":
		m.statusOffset = max(0, m.statusOffset-1)
	case "down", "j":
		m.statusOffset = min(max(0, len(m.statusEntries)-1), m.statusOffset+1)
	case "home", "g":
		m.statusOffset = 0
	case "end", "G":
		m.statusOffset = max(0, len(m.statusEntries)-1)
	}
	return m, nil
}

func (m *Model) closeStatusDialog() {
	m.statusDialog = false
	m.statusEntries = nil
	m.statusLoading = false
	m.statusErr = nil
	m.statusOffset = 0
	m.statusWarning = ""
	m.statusGeneration++ // Invalidate an in-flight result.
}
