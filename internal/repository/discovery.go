package repository

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
)

// Find returns all Git worktrees below root and the unreadable directories
// that were skipped. Both regular repositories and linked worktrees, which
// have a .git file instead of a directory, are supported.
func Find(root string) ([]string, []string, error) {
	var paths []string
	var skipped []string

	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrPermission) {
				skipped = append(skipped, path)
				if entry != nil && entry.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			return err
		}
		if entry.Name() != ".git" {
			return nil
		}

		paths = append(paths, filepath.Dir(path))
		if entry.IsDir() {
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		return nil, skipped, fmt.Errorf("scan %s: %w", root, err)
	}

	return paths, skipped, nil
}
