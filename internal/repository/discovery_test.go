package repository

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func TestFind(t *testing.T) {
	root := t.TempDir()
	regular := filepath.Join(root, "regular")
	linked := filepath.Join(root, "linked")

	mustMkdirAll(t, filepath.Join(regular, ".git", "nested", ".git"))
	mustMkdirAll(t, linked)
	mustMkdirAll(t, filepath.Join(root, "not-a-repository"))
	if err := os.WriteFile(filepath.Join(linked, ".git"), []byte("gitdir: ../regular/.git\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, skipped, err := Find(root)
	if err != nil {
		t.Fatalf("Find() error = %v", err)
	}
	want := []string{linked, regular}
	slices.Sort(want)

	if !slices.Equal(got, want) {
		t.Fatalf("Find() = %v, want %v", got, want)
	}
	if len(skipped) != 0 {
		t.Fatalf("Find() skipped = %v, want none", skipped)
	}
}

func TestFindSkipsUnreadableDirectories(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("permission bits are not enforced for this test environment")
	}

	root := t.TempDir()
	readable := filepath.Join(root, "readable")
	unreadable := filepath.Join(root, "unreadable")
	mustMkdirAll(t, filepath.Join(readable, ".git"))
	mustMkdirAll(t, filepath.Join(unreadable, ".git"))
	if err := os.Chmod(unreadable, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(unreadable, 0o700) })

	got, skipped, err := Find(root)
	if err != nil {
		t.Fatalf("Find() error = %v", err)
	}
	if want := []string{readable}; !slices.Equal(got, want) {
		t.Errorf("Find() paths = %v, want %v", got, want)
	}
	if want := []string{unreadable}; !slices.Equal(skipped, want) {
		t.Errorf("Find() skipped = %v, want %v", skipped, want)
	}
}

func mustMkdirAll(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
}
