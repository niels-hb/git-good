package repository

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/go-git/go-git/v5/plumbing"
)

func TestBranchesAndSwitchBranch(t *testing.T) {
	path, repo := initRepository(t)
	worktree, err := repo.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "file.txt"), []byte("content\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Add("file.txt"); err != nil {
		t.Fatal(err)
	}
	hash := commit(t, worktree, "initial commit")
	if err := repo.Storer.SetReference(plumbing.NewHashReference(plumbing.NewBranchReferenceName("feature"), hash)); err != nil {
		t.Fatal(err)
	}

	branches, err := Branches(path)
	if err != nil {
		t.Fatalf("Branches() error = %v", err)
	}
	if want := []string{"feature", "master"}; !slices.Equal(branches, want) {
		t.Fatalf("Branches() = %v, want %v", branches, want)
	}

	info, err := SwitchBranch(path, "feature")
	if err != nil {
		t.Fatalf("SwitchBranch() error = %v", err)
	}
	if info.Branch != "feature" {
		t.Errorf("current branch = %q, want feature", info.Branch)
	}
	branch, err := currentBranch(repo)
	if err != nil {
		t.Fatal(err)
	}
	if branch != "feature" {
		t.Errorf("repository HEAD branch = %q, want feature", branch)
	}
}
