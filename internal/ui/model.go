package ui

import (
	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/atotto/clipboard"
	"github.com/niels-hb/git-good/internal/repository"
)

// Model is the Bubble Tea application model.
type Model struct {
	table        table.Model
	repositories []repository.Info
	results      <-chan repository.Result
	baseDir      string
	visible      []int
	loading      bool

	selected    map[string]struct{}
	rangeAnchor int

	writeClipboard func(string) error

	searchInput    textinput.Model
	searching      bool
	filter         string
	previousFilter string

	helpDialog bool
	helpOffset int

	confirmOperation   bool
	operationKind      operationKind
	pullAutoStash      bool
	operationTargets   []int
	operationResults   <-chan repository.Result
	operationWorkers   int
	operationRunning   bool
	operationDone      int
	operationTotal     int
	operationFailed    int
	lastOperationError error

	refreshing        bool
	refreshResults    <-chan repository.Result
	refreshTargets    []int
	refreshGeneration uint64
	refreshTimerID    uint64
	loadRepositories  func([]string, int) <-chan repository.Result

	branchDialog    bool
	branchRepo      int
	branches        []string
	branchMatches   []int
	branchCursor    int
	branchInput     textinput.Model
	branchSwitching bool
	listBranches    func(string) ([]string, error)

	statusDialog     bool
	statusRepo       int
	statusEntries    []repository.FileStatus
	statusLoading    bool
	statusErr        error
	statusOffset     int
	statusGeneration uint64
	statusWarning    string
	loadFileStatuses func(string) ([]repository.FileStatus, error)

	message   string
	messageID uint64
	width     int
	height    int
}

type resultMsg struct {
	result repository.Result
}

type loadingDoneMsg struct{}

type messageExpiredMsg struct {
	id uint64
}

// New creates a UI with placeholder rows that are replaced as workers finish.
func New(baseDir string, paths []string, results <-chan repository.Result, workers int) Model {
	repositories := make([]repository.Info, len(paths))
	visible := make([]int, len(paths))
	for i, path := range paths {
		repositories[i] = repository.Info{Path: path, Branch: "…", Status: "…"}
		visible[i] = i
	}

	searchInput := textinput.New()
	searchInput.Prompt = "/"
	searchInput.Placeholder = "search directories"
	branchInput := textinput.New()
	branchInput.Prompt = "/"
	branchInput.Placeholder = "search branches"

	tableStyles := table.DefaultStyles()
	tableStyles.Selected = cursorRowStyle

	model := Model{
		table:            table.New(table.WithFocused(true), table.WithStyles(tableStyles)),
		repositories:     repositories,
		results:          results,
		baseDir:          baseDir,
		visible:          visible,
		loading:          true,
		selected:         make(map[string]struct{}),
		rangeAnchor:      -1,
		writeClipboard:   clipboard.WriteAll,
		searchInput:      searchInput,
		branchInput:      branchInput,
		operationWorkers: workers,
		loadRepositories: repository.Load,
		listBranches:     repository.Branches,
		loadFileStatuses: repository.FileStatuses,
		width:            80,
		height:           24,
	}
	model.refreshTable()
	return model
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(waitForResult(m.results), m.scheduleRefresh())
}

func waitForResult(results <-chan repository.Result) tea.Cmd {
	return func() tea.Msg {
		result, ok := <-results
		if !ok {
			return loadingDoneMsg{}
		}
		return resultMsg{result: result}
	}
}
