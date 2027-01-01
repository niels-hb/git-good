package ui

import tea "charm.land/bubbletea/v2"

type helpEntry struct {
	key         string
	description string
}

var helpEntries = []helpEntry{
	{key: "/", description: "search directories"},
	{key: "space", description: "select entry"},
	{key: "ctrl+space", description: "select range"},
	{key: "ctrl+\\", description: "clear selection"},
	{key: "c", description: "copy directory"},
	{key: "b", description: "switch branch"},
	{key: "f", description: "fetch"},
	{key: "p", description: "pull"},
	{key: "r", description: "refresh repositories"},
	{key: "s", description: "show file status"},
	{key: "?", description: "open/close help"},
	{key: "arrows/j/k", description: "navigate table"},
	{key: "up/down", description: "navigate branches/help"},
	{key: "home/g", description: "go to first entry"},
	{key: "end/G", description: "go to last entry"},
	{key: "pgup", description: "previous page"},
	{key: "pgdown", description: "next page"},
	{key: "u/ctrl+u", description: "half page up"},
	{key: "d/ctrl+d", description: "half page down"},
	{key: "enter", description: "apply/confirm"},
	{key: "y", description: "confirm fetch/pull"},
	{key: "n", description: "cancel fetch/pull"},
	{key: "a/space", description: "toggle pull auto-stash"},
	{key: "esc", description: "cancel/clear/close"},
	{key: "q", description: "quit"},
	{key: "ctrl+c", description: "quit immediately"},
}

func (m Model) openHelp() (Model, tea.Cmd) {
	m.helpDialog = true
	m.helpOffset = 0
	return m, nil
}

func (m Model) updateHelpDialog(msg tea.KeyPressMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "?":
		m.helpDialog = false
		m.helpOffset = 0
	case "q":
		return m, tea.Quit
	case "up", "k":
		m.helpOffset = max(0, m.helpOffset-1)
	case "down", "j":
		m.helpOffset = min(len(helpEntries)-1, m.helpOffset+1)
	case "home", "g":
		m.helpOffset = 0
	case "end", "G":
		m.helpOffset = len(helpEntries) - 1
	}
	return m, nil
}
