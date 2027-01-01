package repository

import "testing"

func TestStatusString(t *testing.T) {
	tests := []struct {
		name   string
		status Status
		want   string
	}{
		{name: "clean", status: Status{}, want: ""},
		{
			name: "all file states and diverged",
			status: Status{
				Conflicted: true,
				Stashed:    true,
				Deleted:    true,
				Renamed:    true,
				Modified:   true,
				Staged:     true,
				Untracked:  true,
				Ahead:      2,
				Behind:     3,
			},
			want: "=$✘»!+?⇕",
		},
		{name: "ahead", status: Status{Ahead: 1}, want: "⇡"},
		{name: "behind", status: Status{Behind: 1}, want: "⇣"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.status.String(); got != test.want {
				t.Fatalf("Status.String() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestSummarizeFiles(t *testing.T) {
	files := []FileStatus{
		{Path: "conflicted", Staging: "=", Worktree: "="},
		{Path: "untracked", Staging: "?", Worktree: "?"},
		{Path: "deleted", Staging: "✘", Worktree: " "},
		{Path: "renamed", Staging: "»", Worktree: " "},
		{Path: "modified", Staging: " ", Worktree: "!"},
		{Path: "staged", Staging: "+", Worktree: " "},
	}

	want := Status{
		Conflicted: true,
		Deleted:    true,
		Renamed:    true,
		Modified:   true,
		Staged:     true,
		Untracked:  true,
	}
	if got := summarizeFiles(files); got != want {
		t.Fatalf("summarizeFiles() = %#v, want %#v", got, want)
	}
}
