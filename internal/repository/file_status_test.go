package repository

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestParsePorcelainStatus(t *testing.T) {
	output := "1 M. N... 100644 100644 100644 1111111 1111111 staged.txt\x00" +
		"1 .M N... 100644 100644 100644 1111111 1111111 tracked file.txt\x00" +
		"2 R. N... 100644 100644 100644 1111111 1111111 R100 new name.txt\x00old name.txt\x00" +
		"u UU N... 100644 100644 100644 100644 1111111 2222222 3333333 conflict.txt\x00" +
		"? untracked.txt\x00" +
		"! ignored.txt\x00"

	got, err := parsePorcelainStatus([]byte(output))
	if err != nil {
		t.Fatalf("parsePorcelainStatus() error = %v", err)
	}
	want := []FileStatus{
		{Path: "conflict.txt", Staging: "=", Worktree: "="},
		{Path: "old name.txt → new name.txt", Staging: "»", Worktree: " "},
		{Path: "staged.txt", Staging: "+", Worktree: " "},
		{Path: "tracked file.txt", Staging: " ", Worktree: "!"},
		{Path: "untracked.txt", Staging: "?", Worktree: "?"},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("parsePorcelainStatus() = %#v, want %#v", got, want)
	}
}

func TestFileStatusesRespectsNestedIgnorePattern(t *testing.T) {
	path, repo := initRepository(t)
	worktree, err := repo.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, ".gitignore"), []byte("**/charts/*.tgz\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Add(".gitignore"); err != nil {
		t.Fatal(err)
	}
	commit(t, worktree, "add ignore rules")

	chartDirectory := filepath.Join(path, "charts", "relution", "charts")
	if err := os.MkdirAll(chartDirectory, 0o755); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(chartDirectory, "mariadb-12.2.9.tgz")
	if err := os.WriteFile(archive, []byte("archive"), 0o600); err != nil {
		t.Fatal(err)
	}

	entries, err := FileStatuses(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("FileStatuses() = %#v, want ignored archive to be excluded", entries)
	}
	if info := Inspect(path); info.Status != "" {
		t.Errorf("Inspect() status = %q, want clean", info.Status)
	}
}

func TestFileStatuses(t *testing.T) {
	path, repo := initRepository(t)
	worktree, err := repo.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	tracked := filepath.Join(path, "tracked.txt")
	if err := os.WriteFile(tracked, []byte("initial\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Add("tracked.txt"); err != nil {
		t.Fatal(err)
	}
	commit(t, worktree, "initial commit")

	if err := os.WriteFile(tracked, []byte("modified\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "staged.txt"), []byte("staged\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Add("staged.txt"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "untracked.txt"), []byte("untracked\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	entries, err := FileStatuses(path)
	if err != nil {
		t.Fatalf("FileStatuses() error = %v", err)
	}
	gotPaths := make([]string, len(entries))
	for i, entry := range entries {
		gotPaths[i] = entry.Path
	}
	if want := []string{"staged.txt", "tracked.txt", "untracked.txt"}; !slices.Equal(gotPaths, want) {
		t.Fatalf("FileStatuses() paths = %v, want %v", gotPaths, want)
	}

	byPath := make(map[string]FileStatus, len(entries))
	for _, entry := range entries {
		byPath[entry.Path] = entry
	}
	assertions := map[string][2]string{
		"staged.txt":    {"+", " "},
		"tracked.txt":   {" ", "!"},
		"untracked.txt": {"?", "?"},
	}
	for path, want := range assertions {
		entry := byPath[path]
		if entry.Staging != want[0] || entry.Worktree != want[1] {
			t.Errorf("%s symbols = %q%q, want %q%q", path, entry.Staging, entry.Worktree, want[0], want[1])
		}
	}
}
