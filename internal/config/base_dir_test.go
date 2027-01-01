package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBaseDirFlagOverridesEnvironment(t *testing.T) {
	home := t.TempDir()
	flagDirectory := t.TempDir()
	environmentDirectory := t.TempDir()
	setHome(t, home)
	t.Setenv(BaseDirEnvironmentVariable, environmentDirectory)

	got, err := BaseDir(flagDirectory)
	if err != nil {
		t.Fatal(err)
	}
	if got != flagDirectory {
		t.Fatalf("BaseDir() = %q, want flag directory %q", got, flagDirectory)
	}
}

func TestBaseDirUsesEnvironment(t *testing.T) {
	setHome(t, t.TempDir())
	environmentDirectory := t.TempDir()
	t.Setenv(BaseDirEnvironmentVariable, environmentDirectory)

	got, err := BaseDir("")
	if err != nil {
		t.Fatal(err)
	}
	if got != environmentDirectory {
		t.Fatalf("BaseDir() = %q, want environment directory %q", got, environmentDirectory)
	}
}

func TestBaseDirFallsBackToCurrentWorkingDirectory(t *testing.T) {
	setHome(t, t.TempDir())
	t.Setenv(BaseDirEnvironmentVariable, "")
	workingDirectory, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	got, err := BaseDir("")
	if err != nil {
		t.Fatal(err)
	}
	if got != workingDirectory {
		t.Fatalf("BaseDir() = %q, want current working directory %q", got, workingDirectory)
	}
}

func TestBaseDirExpandsHome(t *testing.T) {
	home := t.TempDir()
	setHome(t, home)
	t.Setenv(BaseDirEnvironmentVariable, "")
	directory := filepath.Join(home, "src")
	if err := os.Mkdir(directory, 0o755); err != nil {
		t.Fatal(err)
	}

	got, err := BaseDir("~/src")
	if err != nil {
		t.Fatal(err)
	}
	if got != directory {
		t.Fatalf("BaseDir() = %q, want %q", got, directory)
	}
}

func TestBaseDirRejectsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, []byte("content"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := BaseDir(path); err == nil {
		t.Fatal("BaseDir() accepted a file instead of a directory")
	}
}

func setHome(t *testing.T, home string) {
	t.Helper()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
}
