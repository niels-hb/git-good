package repository

import "strings"

// Status contains the repository states represented by Starship's git_status
// module. Clean and up-to-date repositories have an empty status string.
type Status struct {
	Conflicted bool
	Stashed    bool
	Deleted    bool
	Renamed    bool
	Modified   bool
	Staged     bool
	Untracked  bool
	Ahead      int
	Behind     int
}

// String renders Starship's default symbols in their default order.
func (s Status) String() string {
	var status strings.Builder

	if s.Conflicted {
		status.WriteString("=")
	}
	if s.Stashed {
		status.WriteString("$")
	}
	if s.Deleted {
		status.WriteString("✘")
	}
	if s.Renamed {
		status.WriteString("»")
	}
	if s.Modified {
		status.WriteString("!")
	}
	if s.Staged {
		status.WriteString("+")
	}
	if s.Untracked {
		status.WriteString("?")
	}

	switch {
	case s.Ahead > 0 && s.Behind > 0:
		status.WriteString("⇕")
	case s.Ahead > 0:
		status.WriteString("⇡")
	case s.Behind > 0:
		status.WriteString("⇣")
	}

	return status.String()
}

func summarizeFiles(files []FileStatus) Status {
	var summary Status

	for _, file := range files {
		summary.Conflicted = summary.Conflicted || file.Staging == "=" || file.Worktree == "="
		summary.Untracked = summary.Untracked || file.Staging == "?" || file.Worktree == "?"
		summary.Deleted = summary.Deleted || file.Staging == "✘" || file.Worktree == "✘"
		summary.Renamed = summary.Renamed || file.Staging == "»"
		summary.Modified = summary.Modified || file.Worktree == "!"
		summary.Staged = summary.Staged || file.Staging == "+"
	}

	return summary
}
