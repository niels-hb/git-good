package ui

import tea "charm.land/bubbletea/v2"

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.refreshTable()
		return m, nil
	case resultMsg:
		if msg.result.Index >= 0 && msg.result.Index < len(m.repositories) {
			m.repositories[msg.result.Index] = msg.result.Info
			m.refreshTable()
		}
		return m, waitForResult(m.results)
	case loadingDoneMsg:
		m.loading = false
		m.layout()
		return m, nil
	case operationResultMsg:
		return m.updateOperationResult(msg.result)
	case operationDoneMsg:
		return m.finishOperation()
	case branchSwitchedMsg:
		return m.updateBranchSwitched(msg)
	case statusLoadedMsg:
		return m.updateStatusLoaded(msg), nil
	case refreshTickMsg:
		return m.updateRefreshTick(msg.id)
	case refreshResultMsg:
		return m.updateRefreshResult(msg)
	case refreshDoneMsg:
		return m.finishRefresh(msg.generation)
	case tea.FocusMsg:
		return m.startRefresh(false)
	case messageExpiredMsg:
		if msg.id == m.messageID {
			m.message = ""
			m.layout()
		}
		return m, nil
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.confirmOperation {
			return m.updateOperationConfirmation(msg)
		}
		if m.branchDialog {
			return m.updateBranchDialog(msg)
		}
		if m.helpDialog {
			return m.updateHelpDialog(msg)
		}
		if m.statusDialog {
			return m.updateStatusDialog(msg)
		}
		if m.searching {
			return m.updateSearch(msg)
		}
		return m.updateTableKey(msg)
	}

	if m.searching {
		return m.updateSearch(msg)
	}
	if m.branchDialog {
		return m.updateBranchDialog(msg)
	}
	if m.helpDialog || m.statusDialog || m.confirmOperation {
		return m, nil
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m Model) updateTableKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "?":
		return m.openHelp()
	case "/":
		cmd := m.openSearch()
		m.layout()
		return m, cmd
	case "space", " ":
		m.toggleSelection()
		return m, nil
	case "ctrl+space", "ctrl+@":
		m.selectRange()
		return m, nil
	case "ctrl+\\":
		m.clearSelection()
		return m, nil
	case "f":
		return m.requestOperation(fetchOperation)
	case "p":
		return m.requestOperation(pullOperation)
	case "r":
		return m.startRefresh(true)
	case "s":
		return m.openStatusDialog()
	case "c":
		return m.copyDirectory()
	case "b":
		return m.openBranchDialog()
	case "q":
		return m, tea.Quit
	case "esc":
		if m.filter != "" {
			m.filter = ""
			m.searchInput.SetValue("")
			m.refreshVisible()
			return m, nil
		}
		if m.table.Focused() {
			m.table.Blur()
		} else {
			m.table.Focus()
		}
		return m, nil
	case "enter":
		if index, ok := m.highlightedIndex(); ok {
			return m, tea.Printf("Let's go to %s!", m.repositories[index].Path)
		}
		return m, nil
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}
