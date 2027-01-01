package repository

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	git "github.com/go-git/go-git/v5"
	"golang.org/x/crypto/ssh"
)

func TestFetchUpdatesTrackingStatus(t *testing.T) {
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

	results := Fetch([]string{clonePath}, 1)
	result, ok := <-results
	if !ok {
		t.Fatal("Fetch() returned no result")
	}
	if result.Err != nil {
		t.Fatalf("Fetch() error = %v", result.Err)
	}
	if result.Index != 0 || result.Info.Path != clonePath {
		t.Errorf("Fetch() result = (index %d, path %q), want (0, %q)", result.Index, result.Info.Path, clonePath)
	}
	assertInfo(t, result.Info, "master", "⇣")
	if _, ok := <-results; ok {
		t.Fatal("Fetch() returned more than one result")
	}

	result, ok = <-Fetch([]string{clonePath}, 1)
	if !ok {
		t.Fatal("second Fetch() returned no result")
	}
	if result.Err != nil {
		t.Fatalf("already-up-to-date Fetch() error = %v", result.Err)
	}
}

func TestAwaitFetchHonorsDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	release := make(chan struct{})
	err := awaitOperation(ctx, func() error {
		<-release
		return nil
	})
	close(release)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("awaitOperation() error = %v, want context deadline exceeded", err)
	}
}

func TestTimeoutAuthMethodPreservesConfig(t *testing.T) {
	auth := timeoutAuthMethod{AuthMethod: stubAuth{}, timeout: 5 * time.Second}
	config, err := auth.ClientConfig()
	if err != nil {
		t.Fatal(err)
	}
	if config.Timeout != 5*time.Second {
		t.Errorf("SSH timeout = %v, want 5s", config.Timeout)
	}
	if config.User != "git" {
		t.Errorf("SSH user = %q, want git", config.User)
	}
}

type stubAuth struct{}

func (stubAuth) Name() string   { return "stub" }
func (stubAuth) String() string { return "stub" }
func (stubAuth) ClientConfig() (*ssh.ClientConfig, error) {
	return &ssh.ClientConfig{User: "git"}, nil
}
