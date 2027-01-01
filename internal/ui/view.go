package ui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/niels-hb/git-good/internal/version"
)

const (
	messageDuration = 10 * time.Second
	keyColumnWidth  = 12
)

var (
	accentColor = lipgloss.Color("75")
	baseStyle   = lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(accentColor)
	headerStyle = lipgloss.NewStyle().
			BorderBottom(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(accentColor)
	searchStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(accentColor)
	searchActiveStyle = searchStyle.
				BorderForeground(accentColor)
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(accentColor)
	labelStyle   = lipgloss.NewStyle().Bold(true).Foreground(accentColor)
	keyStyle     = lipgloss.NewStyle().Bold(true).Foreground(accentColor)
	mutedStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	messageStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("220"))
	dialogStyle  = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(accentColor).
			Background(lipgloss.Color("234")).
			Padding(1, 2)
)

func (m Model) View() tea.View {
	top := m.topView()
	message := m.messageView()
	tableHeight := m.tableHeight(top, message)

	body := baseStyle.
		Width(max(1, m.width)).
		Height(tableHeight + 2).
		Render(m.table.View())
	if m.confirmOperation {
		body = m.overlayDialog(body, tableHeight+2, m.confirmationContent())
	}
	if m.branchDialog {
		body = m.overlayDialog(body, tableHeight+2, m.branchDialogContent(tableHeight+2))
	}
	if m.helpDialog {
		body = m.overlayDialog(body, tableHeight+2, m.helpDialogContent(tableHeight+2))
	}
	if m.statusDialog {
		body = m.overlayDialog(body, tableHeight+2, m.statusDialogContent(tableHeight+2))
	}

	view := tea.NewView(lipgloss.JoinVertical(lipgloss.Left, top, body, message))
	view.AltScreen = true
	view.ReportFocus = true
	return view
}

func (m Model) topView() string {
	header := m.headerView()
	if m.searching {
		return lipgloss.JoinVertical(lipgloss.Left, header, m.searchView())
	}
	return header
}

func (m Model) headerView() string {
	summary := fmt.Sprintf("%d repositories", len(m.repositories))
	if m.filter != "" {
		summary += fmt.Sprintf(" • %d matches", len(m.visible))
	}
	if len(m.selected) > 0 {
		summary += fmt.Sprintf(" • %d selected", len(m.selected))
	}
	if m.loading {
		summary += " • loading…"
	}
	if m.operationRunning {
		summary += fmt.Sprintf(" • %sing %d/%d", m.operationKind.name(), m.operationDone, m.operationTotal)
	}
	if m.refreshing {
		summary += " • refreshing…"
	}
	if m.branchSwitching {
		summary += " • switching branch…"
	}

	leftLines := []string{
		titleStyle.Render("git-good") + " " + mutedStyle.Render(version.String()),
		mutedStyle.Render(summary),
		labelStyle.Render("Base ") + m.baseDir,
	}
	if m.filter != "" {
		leftLines = append(leftLines, labelStyle.Render("Filter ")+m.filter)
	}
	left := strings.Join(leftLines, "\n")
	keys := strings.Join([]string{
		labelStyle.Render("Keys"),
		keyBinding("/", "search"),
		keyBinding("space", "select"),
		keyBinding("ctrl+space", "select range"),
		keyBinding("ctrl+\\", "clear selection"),
		keyBinding("c", "copy directory"),
		keyBinding("b", "switch branch"),
		keyBinding("f", "fetch"),
		keyBinding("p", "pull"),
		keyBinding("r", "refresh"),
		keyBinding("s", "status"),
		keyBinding("?", "help"),
	}, "\n")
	status := strings.Join([]string{
		labelStyle.Render("Status"),
		"= conflicted",
		"$ stashed",
		"✘ deleted",
		"» renamed",
		"! modified",
		"+ staged",
		"? untracked",
		"⇡ ahead",
		"⇣ behind",
		"⇕ diverged",
	}, "\n")

	widths := headerColumnWidths(max(3, m.width))
	columns := []string{
		lipgloss.NewStyle().Width(widths[0]).Render(left),
		"  ",
		lipgloss.NewStyle().Width(widths[1]).Render(keys),
		"  ",
		lipgloss.NewStyle().Width(widths[2]).Render(status),
	}
	return headerStyle.Width(max(1, m.width)).Render(lipgloss.JoinHorizontal(lipgloss.Top, columns...))
}

func headerColumnWidths(width int) [3]int {
	available := max(3, width-4)
	left := max(1, available*28/100)
	keys := max(1, available*36/100)
	status := max(1, available-left-keys)
	return [3]int{left, keys, status}
}

func keyBinding(key, description string) string {
	formatted := "<" + key + ">"
	padding := max(0, keyColumnWidth-lipgloss.Width(formatted))
	return keyStyle.Render(formatted) + strings.Repeat(" ", padding) + " " + description
}

func (m Model) searchView() string {
	style := searchStyle
	if m.searching {
		style = searchActiveStyle
	}
	return style.Width(max(1, m.width)).Render(m.searchInput.View())
}

func (m Model) messageView() string {
	return messageStyle.
		Width(max(1, m.width)).
		Align(lipgloss.Center).
		Render(m.message)
}

func (m *Model) showMessage(message string) tea.Cmd {
	m.message = message
	m.messageID++
	id := m.messageID
	return tea.Tick(messageDuration, func(time.Time) tea.Msg {
		return messageExpiredMsg{id: id}
	})
}

func (m Model) overlayDialog(body string, bodyHeight int, content string) string {
	dialog := dialogStyle.
		MaxWidth(max(1, m.contentWidth()-2)).
		Render(content)
	x := max(0, (m.width-lipgloss.Width(dialog))/2)
	y := max(0, (bodyHeight-lipgloss.Height(dialog))/2)

	rendered := lipgloss.NewCompositor(
		lipgloss.NewLayer(body),
		lipgloss.NewLayer(dialog).X(x).Y(y).Z(1),
	).Render()
	lines := strings.Split(rendered, "\n")
	if len(lines) > bodyHeight {
		lines = lines[:bodyHeight]
	}
	for len(lines) < bodyHeight {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

func (m Model) confirmationContent() string {
	count := len(m.operationTargets)
	lines := []string{
		titleStyle.Render("Confirm git " + m.operationKind.name()),
		"",
		fmt.Sprintf("%s %d selected repositories?", m.operationKind.title(), count),
		"",
	}
	if count == 1 {
		lines[2] = "Run git " + m.operationKind.name() + " for this repository?"
	}
	if m.operationKind == pullOperation {
		checkbox := "[ ]"
		if m.pullAutoStash {
			checkbox = "[x]"
		}
		lines = append(lines, checkbox+" auto-stash", "")
	}

	maxListed := min(5, count)
	for _, index := range m.operationTargets[:maxListed] {
		lines = append(lines, "  "+m.displayDirectory(m.repositories[index].Path))
	}
	if count > maxListed {
		lines = append(lines, fmt.Sprintf("  … and %d more", count-maxListed))
	}
	controls := "y/enter confirm  •  n/esc cancel"
	if m.operationKind == pullOperation {
		controls = "a/space toggle auto-stash  •  " + controls
	}
	lines = append(lines, "", mutedStyle.Render(controls))
	return strings.Join(lines, "\n")
}

func (m Model) branchDialogContent(bodyHeight int) string {
	lines := []string{
		titleStyle.Render("Switch branch"),
		m.displayDirectory(m.repositories[m.branchRepo].Path),
		m.branchInput.View(),
		"",
	}

	maxBranches := max(1, bodyHeight-10)
	start := max(0, m.branchCursor-maxBranches+1)
	end := min(len(m.branchMatches), start+maxBranches)
	start = max(0, end-maxBranches)
	currentBranch := m.repositories[m.branchRepo].Branch
	for position := start; position < end; position++ {
		branchIndex := m.branchMatches[position]
		prefix := "  "
		if position == m.branchCursor {
			prefix = "> "
		}
		line := prefix + m.branches[branchIndex]
		if m.branches[branchIndex] == currentBranch {
			line += " (current)"
		}
		lines = append(lines, line)
	}
	if len(m.branchMatches) == 0 {
		lines = append(lines, mutedStyle.Render("No matching branches"))
	}
	lines = append(lines, "", mutedStyle.Render("↑/↓ navigate  •  enter switch  •  esc cancel"))
	return strings.Join(lines, "\n")
}

func (m Model) helpDialogContent(bodyHeight int) string {
	visible := max(1, bodyHeight-8)
	start := min(m.helpOffset, max(0, len(helpEntries)-visible))
	end := min(len(helpEntries), start+visible)
	lines := []string{
		titleStyle.Render(fmt.Sprintf("Help (%d-%d of %d)", start+1, end, len(helpEntries))),
		"",
	}
	for _, entry := range helpEntries[start:end] {
		lines = append(lines, keyBinding(entry.key, entry.description))
	}
	lines = append(lines, "", mutedStyle.Render("↑/↓ scroll  •  esc/? close"))
	return strings.Join(lines, "\n")
}

func (m Model) statusDialogContent(bodyHeight int) string {
	lines := []string{
		titleStyle.Render("Status: " + m.displayDirectory(m.repositories[m.statusRepo].Path)),
	}
	if m.statusWarning != "" {
		lines = append(lines, messageStyle.Render(m.statusWarning))
	}
	lines = append(lines, "")

	switch {
	case m.statusLoading:
		lines = append(lines, "Loading status…")
	case m.statusErr != nil:
		lines = append(lines, "Error: "+m.statusErr.Error())
	case len(m.statusEntries) == 0:
		lines = append(lines, "Working tree clean")
	default:
		visible := max(1, bodyHeight-len(lines)-6)
		start := min(m.statusOffset, max(0, len(m.statusEntries)-visible))
		end := min(len(m.statusEntries), start+visible)
		for _, entry := range m.statusEntries[start:end] {
			lines = append(lines, entry.Staging+entry.Worktree+" "+entry.Path)
		}
	}

	lines = append(lines, "", mutedStyle.Render("↑/↓ scroll  •  esc/s close"))
	return strings.Join(lines, "\n")
}

func (m *Model) layout() {
	m.searchInput.SetWidth(max(1, m.width-2))
	m.branchInput.SetWidth(max(20, min(60, m.contentWidth()-8)))
	m.table.SetWidth(m.contentWidth())
	m.table.SetHeight(m.tableHeight(m.topView(), m.messageView()))
}

func (m Model) contentWidth() int {
	return max(1, m.width-2)
}

func (m Model) tableHeight(parts ...string) int {
	reserved := 2 // The table's top and bottom borders.
	for _, part := range parts {
		reserved += lipgloss.Height(part)
	}
	return max(1, m.height-reserved)
}
