package ui

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/niels-hb/git-good/internal/repository"
)

const refreshInterval = 30 * time.Second

type refreshTickMsg struct {
	id uint64
}

type refreshResultMsg struct {
	generation uint64
	result     repository.Result
}

type refreshDoneMsg struct {
	generation uint64
}

func (m *Model) scheduleRefresh() tea.Cmd {
	m.refreshTimerID++
	id := m.refreshTimerID
	return tea.Tick(refreshInterval, func(time.Time) tea.Msg {
		return refreshTickMsg{id: id}
	})
}

func (m Model) startRefresh(manual bool) (Model, tea.Cmd) {
	if m.loading || m.operationRunning || m.branchSwitching || m.confirmOperation || m.branchDialog || m.helpDialog || m.statusDialog {
		if manual {
			cmd := m.showMessage("Wait for the current repository operation to finish.")
			m.layout()
			return m, cmd
		}
		return m, nil
	}
	if m.refreshing {
		if manual {
			cmd := m.showMessage("A repository refresh is already in progress.")
			m.layout()
			return m, cmd
		}
		return m, nil
	}

	m.refreshTimerID++ // Invalidate a pending periodic timer for manual/focus refreshes.
	return m.beginRefresh()
}

func (m Model) updateRefreshTick(id uint64) (Model, tea.Cmd) {
	if id != m.refreshTimerID {
		return m, nil
	}
	if m.loading || m.operationRunning || m.branchSwitching || m.confirmOperation || m.branchDialog || m.helpDialog || m.statusDialog {
		return m, m.scheduleRefresh()
	}
	if m.refreshing {
		return m, nil
	}
	return m.beginRefresh()
}

func (m Model) beginRefresh() (Model, tea.Cmd) {
	m.refreshGeneration++
	generation := m.refreshGeneration
	m.refreshing = true
	m.refreshTargets = m.prioritizedRepositoryIndexes()

	paths := make([]string, 0, len(m.refreshTargets))
	for _, index := range m.refreshTargets {
		paths = append(paths, m.repositories[index].Path)
	}
	m.refreshResults = m.loadRepositories(paths, m.operationWorkers)
	m.layout()
	return m, waitForRefreshResult(m.refreshResults, generation)
}

func (m Model) prioritizedRepositoryIndexes() []int {
	targets := make([]int, 0, len(m.repositories))
	seen := make([]bool, len(m.repositories))
	for _, index := range m.visible {
		if index >= 0 && index < len(m.repositories) && !seen[index] {
			targets = append(targets, index)
			seen[index] = true
		}
	}
	for index := range m.repositories {
		if !seen[index] {
			targets = append(targets, index)
		}
	}
	return targets
}

func (m Model) updateRefreshResult(msg refreshResultMsg) (Model, tea.Cmd) {
	if msg.generation != m.refreshGeneration {
		return m, nil
	}
	if msg.result.Index >= 0 && msg.result.Index < len(m.refreshTargets) {
		index := m.refreshTargets[msg.result.Index]
		m.repositories[index] = msg.result.Info
		m.refreshTable()
	}
	return m, waitForRefreshResult(m.refreshResults, msg.generation)
}

func (m Model) finishRefresh(generation uint64) (Model, tea.Cmd) {
	if generation != m.refreshGeneration {
		return m, nil
	}
	m.refreshing = false
	m.refreshResults = nil
	m.refreshTargets = nil
	m.layout()
	return m, m.scheduleRefresh()
}

func waitForRefreshResult(results <-chan repository.Result, generation uint64) tea.Cmd {
	return func() tea.Msg {
		result, ok := <-results
		if !ok {
			return refreshDoneMsg{generation: generation}
		}
		return refreshResultMsg{generation: generation, result: result}
	}
}
