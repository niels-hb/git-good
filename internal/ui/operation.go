package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/niels-hb/git-good/internal/repository"
)

type operationKind int

const (
	fetchOperation operationKind = iota
	pullOperation
)

func (k operationKind) name() string {
	if k == pullOperation {
		return "pull"
	}
	return "fetch"
}

func (k operationKind) title() string {
	if k == pullOperation {
		return "Pull"
	}
	return "Fetch"
}

type operationResultMsg struct {
	result repository.Result
}

type operationDoneMsg struct{}

func (m Model) requestOperation(kind operationKind) (Model, tea.Cmd) {
	var cmd tea.Cmd
	switch {
	case m.loading:
		cmd = m.showMessage("Wait for repository loading to finish.")
	case m.operationRunning:
		cmd = m.showMessage("A repository operation is already in progress.")
	case m.branchSwitching:
		cmd = m.showMessage("Wait for the branch switch to finish.")
	case m.refreshing:
		cmd = m.showMessage("Wait for the repository refresh to finish.")
	default:
		m.operationKind = kind
		m.operationTargets = m.fetchTargetIndexes()
		if len(m.operationTargets) == 0 {
			cmd = m.showMessage("There is no repository selected.")
			m.layout()
			return m, cmd
		}
		m.confirmOperation = true
	}
	m.layout()
	return m, cmd
}

func (m Model) updateOperationConfirmation(msg tea.KeyPressMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "y", "enter":
		return m.startOperation()
	case "a", "space":
		if m.operationKind == pullOperation {
			m.pullAutoStash = !m.pullAutoStash
		}
	case "n", "esc":
		m.confirmOperation = false
		m.operationTargets = nil
	}
	return m, nil
}

func (m Model) startOperation() (Model, tea.Cmd) {
	m.confirmOperation = false
	m.operationRunning = true
	m.operationDone = 0
	m.operationFailed = 0
	m.operationTotal = len(m.operationTargets)
	m.lastOperationError = nil

	paths := make([]string, 0, len(m.operationTargets))
	for _, index := range m.operationTargets {
		paths = append(paths, m.repositories[index].Path)
	}
	if m.operationKind == pullOperation {
		m.operationResults = repository.PullWithOptions(paths, m.operationWorkers, repository.PullOptions{
			AutoStash: m.pullAutoStash,
		})
	} else {
		m.operationResults = repository.Fetch(paths, m.operationWorkers)
	}
	m.layout()
	return m, waitForOperationResult(m.operationResults)
}

func (m Model) updateOperationResult(result repository.Result) (Model, tea.Cmd) {
	if result.Index >= 0 && result.Index < len(m.operationTargets) {
		index := m.operationTargets[result.Index]
		m.repositories[index] = result.Info
		m.operationDone++
		if result.Err != nil {
			m.operationFailed++
			m.lastOperationError = result.Err
		}
		m.refreshTable()
	}
	return m, waitForOperationResult(m.operationResults)
}

func (m Model) finishOperation() (Model, tea.Cmd) {
	m.operationRunning = false
	succeeded := m.operationTotal - m.operationFailed
	message := fmt.Sprintf("%s complete: %d succeeded, %d failed.", m.operationKind.title(), succeeded, m.operationFailed)
	if m.lastOperationError != nil {
		message += fmt.Sprintf(" Last error: %v", m.lastOperationError)
	}
	m.operationResults = nil
	m.operationTargets = nil
	cmd := m.showMessage(message)
	m.layout()
	return m, cmd
}

func waitForOperationResult(results <-chan repository.Result) tea.Cmd {
	return func() tea.Msg {
		result, ok := <-results
		if !ok {
			return operationDoneMsg{}
		}
		return operationResultMsg{result: result}
	}
}
