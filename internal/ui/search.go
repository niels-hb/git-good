package ui

import tea "charm.land/bubbletea/v2"

func (m *Model) openSearch() tea.Cmd {
	m.previousFilter = m.filter
	m.searching = true
	m.searchInput.SetValue(m.filter)
	m.searchInput.CursorEnd()
	m.table.Blur()
	return m.searchInput.Focus()
}

func (m *Model) closeSearch(accept bool) {
	if !accept {
		m.filter = m.previousFilter
		m.searchInput.SetValue(m.filter)
		m.refreshVisible()
	}
	m.searching = false
	m.searchInput.Blur()
	m.table.Focus()
	m.layout()
}

func (m Model) updateSearch(msg tea.Msg) (Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "enter":
			m.closeSearch(true)
			return m, nil
		case "esc":
			m.closeSearch(false)
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.searchInput, cmd = m.searchInput.Update(msg)
	filter := m.searchInput.Value()
	if filter != m.filter {
		m.filter = filter
		m.refreshVisible()
	}
	return m, cmd
}
