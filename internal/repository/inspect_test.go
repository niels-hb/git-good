package repository

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

func TestInspectWorktree(t *testing.T) {
	path, repo := initRepository(t)
	file := filepath.Join(path, "file.txt")
	if err := os.WriteFile(file, []byte("initial\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	assertInfo(t, Inspect(path), "master", "?")

	worktree, err := repo.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Add("file.txt"); err != nil {
		t.Fatal(err)
	}
	assertInfo(t, Inspect(path), "master", "+")

	commit(t, worktree, "initial commit")
	assertInfo(t, Inspect(path), "master", "")

	if err := os.WriteFile(file, []byte("modified\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	assertInfo(t, Inspect(path), "master", "!")
}

func TestInspectDetectsStash(t *testing.T) {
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

	if err := repo.Storer.SetReference(plumbing.NewHashReference(stashReference, hash)); err != nil {
		t.Fatal(err)
	}
	assertInfo(t, Inspect(path), "master", "$")
}

func TestUpstreamStatus(t *testing.T) {
	path, repo := initRepository(t)
	worktree, err := repo.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(path, "file.txt")
	if err := os.WriteFile(file, []byte("first\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Add("file.txt"); err != nil {
		t.Fatal(err)
	}
	first := commit(t, worktree, "first commit")

	if err := os.WriteFile(file, []byte("second\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Add("file.txt"); err != nil {
		t.Fatal(err)
	}
	second := commit(t, worktree, "second commit")

	upstreamName := plumbing.NewRemoteReferenceName("origin", "master")
	if err := repo.Storer.SetReference(plumbing.NewHashReference(upstreamName, first)); err != nil {
		t.Fatal(err)
	}
	repoConfig, err := repo.Config()
	if err != nil {
		t.Fatal(err)
	}
	repoConfig.Branches["master"] = &config.Branch{
		Name:   "master",
		Remote: "origin",
		Merge:  plumbing.NewBranchReferenceName("master"),
	}
	if err := repo.SetConfig(repoConfig); err != nil {
		t.Fatal(err)
	}

	assertInfo(t, Inspect(path), "master", "⇡")

	if err := repo.Storer.SetReference(plumbing.NewHashReference(plumbing.NewBranchReferenceName("master"), first)); err != nil {
		t.Fatal(err)
	}
	if err := repo.Storer.SetReference(plumbing.NewHashReference(upstreamName, second)); err != nil {
		t.Fatal(err)
	}

	ahead, behind, err := upstreamStatus(repo, "master")
	if err != nil {
		t.Fatalf("upstreamStatus() error = %v", err)
	}
	if ahead != 0 || behind != 1 {
		t.Fatalf("upstreamStatus() = (%d, %d), want (0, 1)", ahead, behind)
	}
}

func initRepository(t *testing.T) (string, *git.Repository) {
	t.Helper()
	path := t.TempDir()
	repo, err := git.PlainInit(path, false)
	if err != nil {
		t.Fatal(err)
	}
	return path, repo
}

func commit(t *testing.T, worktree *git.Worktree, message string) plumbing.Hash {
	t.Helper()
	hash, err := worktree.Commit(message, &git.CommitOptions{
		Author: &object.Signature{
			Name:  "Test User",
			Email: "test@example.com",
			When:  time.Unix(1, 0),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return hash
}

func assertInfo(t *testing.T, info Info, branch, status string) {
	t.Helper()
	if info.Err != nil {
		t.Fatalf("Inspect() error = %v", info.Err)
	}
	if info.Branch != branch || info.Status != status {
		t.Fatalf("Inspect() = (branch %q, status %q), want (%q, %q)", info.Branch, info.Status, branch, status)
	}
}
