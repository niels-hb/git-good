package ui

import (
	"slices"
	"strings"
	"testing"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/niels-hb/git-good/internal/repository"
)

func TestDirectoryFormatting(t *testing.T) {
	model := newTestModel()

	if got := model.displayDirectory("/base/alpha/one"); got != "alpha / one" {
		t.Fatalf("displayDirectory() = %q, want %q", got, "alpha / one")
	}
	if got := model.displayDirectory("/base"); got != "." {
		t.Fatalf("displayDirectory(base) = %q, want %q", got, ".")
	}
}

func TestViewFillsTerminal(t *testing.T) {
	model := newTestModel()
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	model = updated.(Model)

	view := model.View()
	if got := lipgloss.Width(view.Content); got != 100 {
		t.Errorf("view width = %d, want 100", got)
	}
	if got := lipgloss.Height(view.Content); got != 30 {
		t.Errorf("view height = %d, want 30", got)
	}
	if got := model.table.Width(); got != 98 {
		t.Errorf("table width = %d, want 98", got)
	}
}

func TestFitColumnsToWidth(t *testing.T) {
	columns := []table.Column{{Title: "Directory"}, {Title: "Branch"}, {Title: "Status"}}
	rows := []table.Row{{"a / much / longer / directory", "feature/long-branch", "modified"}}
	fitColumns(columns, rows)

	fitColumnsToWidth(columns, 70)
	if got := columnsWidth(columns); got != 70 {
		t.Fatalf("expanded width = %d, want 70", got)
	}

	fitColumnsToWidth(columns, 20)
	if got := columnsWidth(columns); got != 20 {
		t.Fatalf("shrunk width = %d, want 20", got)
	}
}

func TestSlashOpensSearchAndFilters(t *testing.T) {
	model := newTestModel()
	updated, _ := model.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	model = updated.(Model)
	if !model.searching {
		t.Fatal("slash did not open the search input")
	}

	updated, _ = model.Update(tea.KeyPressMsg{Code: 'b', Text: "b"})
	model = updated.(Model)
	if model.filter != "b" {
		t.Fatalf("filter = %q, want %q", model.filter, "b")
	}
	if got, want := model.visible, []int{1, 2}; !slices.Equal(got, want) {
		t.Fatalf("visible indexes = %v, want %v", got, want)
	}

	updated, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	model = updated.(Model)
	if model.searching || model.filter != "" || len(model.visible) != len(model.repositories) {
		t.Error("escape did not cancel search and restore the rows")
	}
}

func TestSearchFiltersAndCancelRestores(t *testing.T) {
	model := newTestModel()
	_ = model.openSearch()
	model.searchInput.SetValue("ALPHA")
	model.filter = "ALPHA"
	model.refreshVisible()

	if want := []int{0, 2}; !slices.Equal(model.visible, want) {
		t.Fatalf("visible indexes = %v, want %v", model.visible, want)
	}

	model.closeSearch(false)
	if model.filter != "" {
		t.Errorf("filter after cancel = %q, want empty", model.filter)
	}
	if len(model.visible) != len(model.repositories) {
		t.Errorf("visible rows after cancel = %d, want %d", len(model.visible), len(model.repositories))
	}
	if model.searching {
		t.Error("search input is still active after cancel")
	}
}

func TestSelectionRangeAndClear(t *testing.T) {
	model := newTestModel()
	updated, _ := model.Update(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	model = updated.(Model)

	if len(model.selected) != 1 {
		t.Fatalf("selected rows = %d, want 1", len(model.selected))
	}
	if got := len(model.table.Columns()); got != 3 {
		t.Fatalf("table columns = %d, want 3", got)
	}
	wantRow := table.Row{
		styleSelectedCell("alpha / one"),
		styleSelectedCell("…"),
		styleSelectedCell("…"),
	}
	for column, wantCell := range wantRow {
		if got := model.table.Rows()[0][column]; got != wantCell {
			t.Errorf("selected cell %d = %q, want green cell %q", column, got, wantCell)
		}
	}
	if strings.Contains(strings.Join(model.table.Rows()[0], ""), "\x1b[0m") {
		t.Error("selected cells reset the cursor row background")
	}

	model.table.SetCursor(1)
	updated, _ = model.Update(tea.KeyPressMsg{Code: tea.KeySpace, Mod: tea.ModCtrl})
	model = updated.(Model)
	if len(model.selected) != 2 {
		t.Fatalf("selected rows after range = %d, want 2", len(model.selected))
	}

	updated, _ = model.Update(tea.KeyPressMsg{Code: '\\', Mod: tea.ModCtrl})
	model = updated.(Model)
	if len(model.selected) != 0 {
		t.Fatalf("selected rows after clear = %d, want 0", len(model.selected))
	}
}

func TestRangeSelectionAfterDeselectingLatestEntry(t *testing.T) {
	model := newTestModel()
	space := tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}

	updated, _ := model.Update(space)
	model = updated.(Model)
	model.table.SetCursor(1)
	updated, _ = model.Update(space)
	model = updated.(Model)
	updated, _ = model.Update(space)
	model = updated.(Model)

	if model.rangeAnchor != 0 {
		t.Fatalf("range anchor after deselection = %d, want 0", model.rangeAnchor)
	}
	updated, _ = model.Update(tea.KeyPressMsg{Code: tea.KeySpace, Mod: tea.ModCtrl})
	model = updated.(Model)
	if len(model.selected) != 2 {
		t.Fatalf("selected rows after range selection = %d, want 2", len(model.selected))
	}
}

func TestFetchTargets(t *testing.T) {
	model := newTestModel()
	model.table.SetCursor(1)

	if got, want := model.fetchTargetIndexes(), []int{1}; !slices.Equal(got, want) {
		t.Fatalf("highlighted fetch target = %v, want %v", got, want)
	}

	model.selected[model.repositories[0].Path] = struct{}{}
	model.selected[model.repositories[2].Path] = struct{}{}
	if got, want := model.fetchTargetIndexes(), []int{0, 2}; !slices.Equal(got, want) {
		t.Fatalf("selected fetch targets = %v, want %v", got, want)
	}

	updated, _ := model.requestOperation(fetchOperation)
	model = updated
	if !model.confirmOperation {
		t.Error("fetch confirmation did not open")
	}
	if got, want := model.operationTargets, []int{0, 2}; !slices.Equal(got, want) {
		t.Errorf("confirmation targets = %v, want %v", got, want)
	}

	updatedModel, _ := model.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	model = updatedModel.(Model)
	if model.confirmOperation || model.operationRunning {
		t.Error("escape did not cancel the fetch confirmation")
	}
}

func TestFetchDialogOverlaysTable(t *testing.T) {
	model := newTestModel()
	updated, _ := model.requestOperation(fetchOperation)
	model = updated

	view := model.View()
	if got := lipgloss.Height(view.Content); got != model.height {
		t.Errorf("dialog view height = %d, want %d", got, model.height)
	}
	content := ansi.Strip(view.Content)
	if !strings.Contains(content, "Directory") || !strings.Contains(content, "alpha / one") {
		t.Error("table content disappeared behind the fetch dialog")
	}
	if !strings.Contains(content, "Confirm git fetch") {
		t.Error("fetch dialog is not visible")
	}
}

func TestMessageWrapsWithoutTruncating(t *testing.T) {
	model := newTestModel()
	model.width = 32
	model.message = "fetch origin failed with a very long error message that must remain fully visible"

	view := model.messageView()
	if got := lipgloss.Height(view); got < 2 {
		t.Fatalf("message height = %d, want multiple lines", got)
	}
	plain := ansi.Strip(view)
	if strings.Contains(plain, "…") {
		t.Error("message was ellipsized")
	}
	got := strings.Join(strings.Fields(plain), " ")
	want := strings.Join(strings.Fields(model.message), " ")
	if got != want {
		t.Errorf("message content = %q, want %q", got, want)
	}
}

func TestMessageIsCenteredAndExpires(t *testing.T) {
	model := newTestModel()
	model.width = 81
	_ = model.showMessage("hello")

	message := ansi.Strip(model.messageView())
	if got := strings.Index(message, "hello"); got != 38 {
		t.Errorf("message starts at column %d, want 38", got)
	}
	if strings.Contains(ansi.Strip(model.headerView()), "Message") {
		t.Error("temporary message is rendered in the information header")
	}

	staleID := model.messageID - 1
	updated, _ := model.Update(messageExpiredMsg{id: staleID})
	model = updated.(Model)
	if model.message != "hello" {
		t.Error("stale timer cleared the current message")
	}

	updated, _ = model.Update(messageExpiredMsg{id: model.messageID})
	model = updated.(Model)
	if model.message != "" {
		t.Error("current timer did not clear the message")
	}
}

func TestHeaderUsesColumnsAndSearchIsBorderedAboveTable(t *testing.T) {
	model := newTestModel()
	header := ansi.Strip(model.headerView())
	firstLine := strings.Split(header, "\n")[0]
	for _, value := range []string{"git-good", "Keys", "Status"} {
		if !strings.Contains(firstLine, value) {
			t.Errorf("header first line does not contain %q", value)
		}
	}
	for _, value := range []string{"<c>", "copy directory", "<b>", "switch branch", "<ctrl+space>", "select range"} {
		if !strings.Contains(header, value) {
			t.Errorf("header does not contain keybinding %q", value)
		}
	}

	content := ansi.Strip(model.View().Content)
	if strings.Contains(content, "search directories") {
		t.Error("search box is visible before search is activated")
	}

	updated, _ := model.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	model = updated.(Model)
	search := model.searchView()
	if got := lipgloss.Height(search); got != 3 {
		t.Errorf("search box height = %d, want 3", got)
	}
	plainSearch := ansi.Strip(search)
	if !strings.Contains(plainSearch, "┌") || !strings.Contains(plainSearch, "└") {
		t.Error("search input does not have a rectangle border")
	}

	content = ansi.Strip(model.View().Content)
	headerPosition := strings.Index(content, "Base")
	searchPosition := strings.Index(content, "search directories")
	tablePosition := strings.Index(content, "Directory")
	if !(headerPosition < searchPosition && searchPosition < tablePosition) {
		t.Error("search box is not between the information header and table")
	}

	bottomLine := strings.Split(content, "\n")[model.height-1]
	if strings.Contains(bottomLine, "/ search") {
		t.Error("keybindings are still rendered at the bottom")
	}

	updated, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model = updated.(Model)
	if strings.Contains(ansi.Strip(model.View().Content), "search directories") {
		t.Error("search box is still visible after search is applied")
	}
}

func TestCopyDirectory(t *testing.T) {
	model := newTestModel()
	var copied string
	model.writeClipboard = func(value string) error {
		copied = value
		return nil
	}

	updated, _ := model.Update(tea.KeyPressMsg{Code: 'c', Text: "c"})
	model = updated.(Model)
	if copied != "alpha/one" {
		t.Errorf("clipboard = %q, want %q", copied, "alpha/one")
	}
	if !strings.Contains(model.message, "Copied alpha/one") {
		t.Errorf("message = %q, want copy confirmation", model.message)
	}
}

func TestBranchDialogNavigationAndOverlay(t *testing.T) {
	model := newTestModel()
	model.height = 40
	model.refreshTable()
	model.branchDialog = true
	model.branchRepo = 0
	model.branches = []string{"feature", "main"}
	model.branchMatches = []int{0, 1}
	model.branchCursor = 0
	model.repositories[0].Branch = "main"

	updated, _ := model.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	model = updated.(Model)
	if model.branchCursor != 1 {
		t.Fatalf("branch cursor = %d, want 1", model.branchCursor)
	}
	content := ansi.Strip(model.View().Content)
	if !strings.Contains(content, "Switch branch") || !strings.Contains(content, "> main (current)") {
		t.Error("branch dialog does not show the highlighted current branch")
	}
	if !strings.Contains(content, "Directory") || !strings.Contains(content, "alpha / one") {
		t.Error("table content disappeared behind the branch dialog")
	}

	updated, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	model = updated.(Model)
	if model.branchDialog {
		t.Error("escape did not close the branch dialog")
	}
}

func TestPullConfirmation(t *testing.T) {
	model := newTestModel()
	updated, _ := model.Update(tea.KeyPressMsg{Code: 'p', Text: "p"})
	model = updated.(Model)
	if !model.confirmOperation || model.operationKind != pullOperation {
		t.Fatal("p did not open the pull confirmation")
	}
	if !strings.Contains(model.confirmationContent(), "git pull") {
		t.Error("confirmation does not describe git pull")
	}
	if !strings.Contains(model.confirmationContent(), "[ ] auto-stash") {
		t.Error("pull dialog does not show the unchecked auto-stash checkbox")
	}

	updated, _ = model.Update(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	model = updated.(Model)
	if !model.pullAutoStash || !strings.Contains(model.confirmationContent(), "[x] auto-stash") {
		t.Error("space did not enable the auto-stash checkbox")
	}
	updated, _ = model.Update(tea.KeyPressMsg{Code: 'a', Text: "a"})
	model = updated.(Model)
	if model.pullAutoStash {
		t.Error("a did not toggle auto-stash off")
	}
}

func TestRefreshPrioritizesVisibleAndRejectsStaleResults(t *testing.T) {
	model := newTestModel()
	model.visible = []int{2, 0}
	model.refreshTable()
	results := make(chan repository.Result, len(model.repositories))
	var loadedPaths []string
	model.loadRepositories = func(paths []string, _ int) <-chan repository.Result {
		loadedPaths = slices.Clone(paths)
		return results
	}

	updated, cmd := model.startRefresh(true)
	model = updated
	wantPaths := []string{model.repositories[2].Path, model.repositories[0].Path, model.repositories[1].Path}
	if !slices.Equal(loadedPaths, wantPaths) {
		t.Fatalf("refresh paths = %v, want %v", loadedPaths, wantPaths)
	}
	if !model.refreshing {
		t.Fatal("refresh did not start")
	}

	results <- repository.Result{Index: 0, Info: repository.Info{Path: wantPaths[0], Branch: "updated", Status: "!"}}
	updatedModel, nextCmd := model.Update(cmd())
	cmd = nextCmd
	model = updatedModel.(Model)
	if model.repositories[2].Branch != "updated" {
		t.Errorf("visible repository branch = %q, want updated", model.repositories[2].Branch)
	}
	generation := model.refreshGeneration
	close(results)
	updatedModel, _ = model.Update(cmd())
	model = updatedModel.(Model)
	if model.refreshing {
		t.Error("refresh did not finish")
	}

	model.repositories[0].Branch = "current"
	updatedModel, _ = model.Update(refreshResultMsg{
		generation: generation - 1,
		result:     repository.Result{Index: 0, Info: repository.Info{Path: wantPaths[0], Branch: "stale"}},
	})
	model = updatedModel.(Model)
	if model.repositories[0].Branch != "current" {
		t.Error("stale refresh result overwrote newer repository information")
	}
}

func TestManualAndFocusRefresh(t *testing.T) {
	for _, test := range []struct {
		name string
		msg  tea.Msg
	}{
		{name: "manual", msg: tea.KeyPressMsg{Code: 'r', Text: "r"}},
		{name: "focus", msg: tea.FocusMsg{}},
	} {
		t.Run(test.name, func(t *testing.T) {
			model := newTestModel()
			results := make(chan repository.Result)
			model.loadRepositories = func([]string, int) <-chan repository.Result { return results }
			updated, _ := model.Update(test.msg)
			model = updated.(Model)
			if !model.refreshing {
				t.Error("refresh did not start")
			}
			close(results)
		})
	}
}

func TestBranchSearchFiltersAndEnterSwitches(t *testing.T) {
	model := newTestModel()
	model.listBranches = func(string) ([]string, error) {
		return []string{"feature", "main", "fix"}, nil
	}
	updated, _ := model.openBranchDialog()
	model = updated
	if !model.branchInput.Focused() {
		t.Fatal("branch search was not focused when the dialog opened")
	}

	for _, key := range "fix" {
		updatedModel, _ := model.Update(tea.KeyPressMsg{Code: key, Text: string(key)})
		model = updatedModel.(Model)
	}
	if got, want := model.branchMatches, []int{2}; !slices.Equal(got, want) {
		t.Fatalf("branch matches = %v, want %v", got, want)
	}
	if !strings.Contains(ansi.Strip(model.branchDialogContent(20)), "> fix") {
		t.Error("filtered branch is not highlighted")
	}

	updatedModel, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model = updatedModel.(Model)
	if model.branchDialog || !model.branchSwitching || cmd == nil {
		t.Error("enter did not start switching to the highlighted branch")
	}
}

func TestRefreshDoesNotOverlap(t *testing.T) {
	model := newTestModel()
	model.refreshing = true
	called := false
	model.loadRepositories = func([]string, int) <-chan repository.Result {
		called = true
		return nil
	}
	updated, _ := model.startRefresh(true)
	model = updated
	if called {
		t.Error("a second refresh worker was started")
	}
	if !strings.Contains(model.message, "already in progress") {
		t.Error("overlapping refresh was not reported")
	}
}

func TestKeyBindingFormatting(t *testing.T) {
	for _, test := range []struct {
		key         string
		description string
	}{
		{key: "/", description: "search"},
		{key: "space", description: "select"},
		{key: "ctrl+space", description: "select range"},
		{key: "arrows/j/k", description: "navigate"},
	} {
		formatted := keyBinding(test.key, test.description)
		plain := ansi.Strip(formatted)
		if !strings.HasPrefix(plain, "<"+test.key+">") {
			t.Errorf("key %q is not wrapped in angle brackets: %q", test.key, plain)
		}
		if got := strings.Index(plain, test.description); got != keyColumnWidth+1 {
			t.Errorf("description for %q starts at %d, want %d", test.key, got, keyColumnWidth+1)
		}
		if formatted == plain {
			t.Errorf("key %q is not colorized", test.key)
		}
	}
}

func TestHelpDialogContainsSecondaryKeybindings(t *testing.T) {
	model := newTestModel()
	model.height = 40
	model.refreshTable()

	header := ansi.Strip(model.headerView())
	for _, key := range []string{"<q>", "<esc>", "<enter>", "<arrows/j/k>"} {
		if strings.Contains(header, key) {
			t.Errorf("information header still contains %s", key)
		}
	}
	if !strings.Contains(header, "<?>") {
		t.Error("information header does not advertise the help dialog")
	}

	updated, _ := model.Update(tea.KeyPressMsg{Code: '?', Text: "?"})
	model = updated.(Model)
	if !model.helpDialog {
		t.Fatal("? did not open the help dialog")
	}
	updated, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnd})
	model = updated.(Model)
	content := ansi.Strip(model.View().Content)
	for _, value := range []string{"<esc>", "<q>", "<ctrl+c>", "quit immediately"} {
		if !strings.Contains(content, value) {
			t.Errorf("help dialog does not contain %q", value)
		}
	}
	if !strings.Contains(content, "Directory") {
		t.Error("table content disappeared behind the help dialog")
	}

	updated, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	model = updated.(Model)
	if model.helpDialog {
		t.Error("escape did not close the help dialog")
	}
}

func TestStatusDialogShowsHighlightedRepositoryFiles(t *testing.T) {
	model := newTestModel()
	model.height = 40
	model.refreshTable()
	model.table.SetCursor(1)
	model.selected[model.repositories[0].Path] = struct{}{}
	model.selected[model.repositories[1].Path] = struct{}{}
	var inspectedPath string
	model.loadFileStatuses = func(path string) ([]repository.FileStatus, error) {
		inspectedPath = path
		return []repository.FileStatus{
			{Path: "file.txt", Staging: " ", Worktree: "!"},
			{Path: "new.txt", Staging: "?", Worktree: "?"},
		}, nil
	}

	updated, cmd := model.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	model = updated.(Model)
	if !model.statusDialog || !model.statusLoading {
		t.Fatal("s did not open the status dialog in loading state")
	}
	updated, _ = model.Update(cmd())
	model = updated.(Model)
	if inspectedPath != model.repositories[1].Path {
		t.Errorf("inspected path = %q, want highlighted repository %q", inspectedPath, model.repositories[1].Path)
	}

	content := ansi.Strip(model.statusDialogContent(30))
	for _, value := range []string{
		"Status: beta / two",
		"Multiple repositories selected",
		" ! file.txt",
		"?? new.txt",
	} {
		if !strings.Contains(content, value) {
			t.Errorf("status dialog does not contain %q", value)
		}
	}
	if !strings.Contains(ansi.Strip(model.View().Content), "Directory") {
		t.Error("table content disappeared behind the status dialog")
	}

	updated, _ = model.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	model = updated.(Model)
	if model.statusDialog {
		t.Error("s did not close the status dialog")
	}
}

func newTestModel() Model {
	paths := []string{
		"/base/alpha/one",
		"/base/beta/two",
		"/base/alphabet/three",
	}
	results := make(chan repository.Result)
	close(results)
	model := New("/base", paths, results, 1)
	model.loading = false
	return model
}
