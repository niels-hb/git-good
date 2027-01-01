// Package config resolves application configuration from flags and the environment.
package config

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const BaseDirEnvironmentVariable = "GIT_GOOD_BASE_DIR"

// BaseDir resolves the scan root using the flag, environment, and current
// working directory in that order. The returned path is absolute and readable.
func BaseDir(flagValue string) (string, error) {
	candidate := flagValue
	if candidate == "" {
		candidate = os.Getenv(BaseDirEnvironmentVariable)
	}
	if candidate == "" {
		workingDirectory, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("determine current working directory: %w", err)
		}
		candidate = workingDirectory
	}

	expanded, err := expandHome(candidate)
	if err != nil {
		return "", err
	}
	absolute, err := filepath.Abs(expanded)
	if err != nil {
		return "", fmt.Errorf("resolve base directory %s: %w", expanded, err)
	}
	if err := validateReadableDirectory(absolute); err != nil {
		return "", err
	}
	return absolute, nil
}

func expandHome(path string) (string, error) {
	if path != "~" && !strings.HasPrefix(path, "~/") && !strings.HasPrefix(path, `~\`) {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("expand %s: %w", path, err)
	}
	if path == "~" {
		return home, nil
	}
	return filepath.Join(home, strings.TrimLeft(path[1:], `/\`)), nil
}

func validateReadableDirectory(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("access base directory %s: %w", path, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("base path %s is not a directory", path)
	}

	directory, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open base directory %s: %w", path, err)
	}
	defer directory.Close()
	if _, err := directory.Readdirnames(1); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("read base directory %s: %w", path, err)
	}
	return nil
}
