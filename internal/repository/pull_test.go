package repository

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

func TestPullUpdatesWorktreeAndStatus(t *testing.T) {
	sourcePath, sourceRepo := initRepository(t)
	sourceWorktree, err := sourceRepo.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	sourceFile := filepath.Join(sourcePath, "file.txt")
	if err := os.WriteFile(sourceFile, []byte("first\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := sourceWorktree.Add("file.txt"); err != nil {
		t.Fatal(err)
	}
	commit(t, sourceWorktree, "first commit")

	clonePath := filepath.Join(t.TempDir(), "clone")
	if _, err := git.PlainClone(clonePath, false, &git.CloneOptions{URL: sourcePath}); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(sourceFile, []byte("second\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := sourceWorktree.Add("file.txt"); err != nil {
		t.Fatal(err)
	}
	commit(t, sourceWorktree, "second commit")

	result, ok := <-Pull([]string{clonePath}, 1)
	if !ok {
		t.Fatal("Pull() returned no result")
	}
	if result.Err != nil {
		t.Fatalf("Pull() error = %v", result.Err)
	}
	assertInfo(t, result.Info, "master", "")
	content, err := os.ReadFile(filepath.Join(clonePath, "file.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "second\n" {
		t.Errorf("pulled file content = %q, want %q", content, "second\n")
	}
}

func TestPullWithAutoStashRestoresChanges(t *testing.T) {
	sourcePath, sourceRepo := initRepository(t)
	sourceWorktree, err := sourceRepo.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	sourceFile := filepath.Join(sourcePath, "file.txt")
	if err := os.WriteFile(sourceFile, []byte("first\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := sourceWorktree.Add("file.txt"); err != nil {
		t.Fatal(err)
	}
	commit(t, sourceWorktree, "first commit")

	clonePath := filepath.Join(t.TempDir(), "clone")
	cloneRepo, err := git.PlainClone(clonePath, false, &git.CloneOptions{URL: sourcePath})
	if err != nil {
		t.Fatal(err)
	}
	cloneConfig, err := cloneRepo.Config()
	if err != nil {
		t.Fatal(err)
	}
	cloneConfig.User.Name = "Test User"
	cloneConfig.User.Email = "test@example.com"
	if err := cloneRepo.SetConfig(cloneConfig); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(sourceFile, []byte("second\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := sourceWorktree.Add("file.txt"); err != nil {
		t.Fatal(err)
	}
	commit(t, sourceWorktree, "second commit")

	localFile := filepath.Join(clonePath, "local.txt")
	if err := os.WriteFile(localFile, []byte("local\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	result, ok := <-PullWithOptions([]string{clonePath}, 1, PullOptions{AutoStash: true})
	if !ok {
		t.Fatal("PullWithOptions() returned no result")
	}
	if result.Err != nil {
		t.Fatalf("PullWithOptions() error = %v", result.Err)
	}
	assertInfo(t, result.Info, "master", "?")

	content, err := os.ReadFile(filepath.Join(clonePath, "file.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "second\n" {
		t.Errorf("pulled file content = %q, want second", content)
	}
	localContent, err := os.ReadFile(localFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(localContent) != "local\n" {
		t.Errorf("restored local content = %q, want local", localContent)
	}
	if _, err := cloneRepo.Reference(stashReference, false); !errors.Is(err, plumbing.ErrReferenceNotFound) {
		t.Errorf("auto-stash was not removed after restoration: %v", err)
	}
}
