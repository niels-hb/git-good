package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/niels-hb/git-good/internal/repository"
)

type branchSwitchedMsg struct {
	index  int
	branch string
	info   repository.Info
	err    error
}

func (m Model) openBranchDialog() (Model, tea.Cmd) {
	if m.loading || m.operationRunning || m.branchSwitching || m.refreshing {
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
	branches, err := m.listBranches(m.repositories[index].Path)
	if err != nil {
		cmd := m.showMessage(fmt.Sprintf("Cannot list branches: %v", err))
		m.layout()
		return m, cmd
	}
	if len(branches) == 0 {
		cmd := m.showMessage("This repository has no local branches.")
		m.layout()
		return m, cmd
	}

	m.branchDialog = true
	m.branchRepo = index
	m.branches = branches
	m.branchMatches = make([]int, len(branches))
	for i := range branches {
		m.branchMatches[i] = i
	}
	m.branchCursor = 0
	currentBranch := m.repositories[index].Branch
	for position, branchIndex := range m.branchMatches {
		if branches[branchIndex] == currentBranch {
			m.branchCursor = position
			break
		}
	}
	m.branchInput.Reset()
	m.branchInput.SetWidth(max(20, min(60, m.contentWidth()-8)))
	m.table.Blur()
	cmd := m.branchInput.Focus()
	return m, cmd
}

func (m Model) updateBranchDialog(msg tea.Msg) (Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc":
			m.closeBranchDialog()
			return m, nil
		case "up":
			m.branchCursor = max(0, m.branchCursor-1)
			return m, nil
		case "down":
			m.branchCursor = min(max(0, len(m.branchMatches)-1), m.branchCursor+1)
			return m, nil
		case "enter":
			if len(m.branchMatches) == 0 {
				return m, nil
			}
			branch := m.branches[m.branchMatches[m.branchCursor]]
			path := m.repositories[m.branchRepo].Path
			m.closeBranchDialog()
			m.branchSwitching = true
			m.layout()
			return m, switchBranch(m.branchRepo, path, branch)
		}
	}

	previousQuery := m.branchInput.Value()
	var cmd tea.Cmd
	m.branchInput, cmd = m.branchInput.Update(msg)
	if m.branchInput.Value() != previousQuery {
		m.filterBranches()
	}
	return m, cmd
}

func (m *Model) filterBranches() {
	query := strings.ToLower(m.branchInput.Value())
	m.branchMatches = m.branchMatches[:0]
	for index, branch := range m.branches {
		if strings.Contains(strings.ToLower(branch), query) {
			m.branchMatches = append(m.branchMatches, index)
		}
	}
	m.branchCursor = 0
}

func (m *Model) closeBranchDialog() {
	m.branchDialog = false
	m.branches = nil
	m.branchMatches = nil
	m.branchCursor = 0
	m.branchInput.Blur()
	m.branchInput.Reset()
	m.table.Focus()
}

func switchBranch(index int, path, branch string) tea.Cmd {
	return func() tea.Msg {
		info, err := repository.SwitchBranch(path, branch)
		return branchSwitchedMsg{index: index, branch: branch, info: info, err: err}
	}
}

func (m Model) updateBranchSwitched(msg branchSwitchedMsg) (Model, tea.Cmd) {
	m.branchSwitching = false
	var message string
	if msg.err != nil {
		message = fmt.Sprintf("Branch switch failed: %v", msg.err)
	} else {
		m.repositories[msg.index] = msg.info
		message = fmt.Sprintf("%s: switched to %s.", m.relativeDirectory(msg.info.Path), msg.branch)
		m.refreshTable()
	}
	cmd := m.showMessage(message)
	m.layout()
	return m, cmd
}
