package repository

import (
	"bytes"
	"context"
	"fmt"
	"sort"
	"strings"
)

// FileStatus describes one path using the same symbols as the repository
// summary. Staging and Worktree each contain one symbol or a space.
type FileStatus struct {
	Path     string
	Staging  string
	Worktree string
}

// FileStatuses returns the current file status sorted by path using Git's own
// ignore handling and porcelain-v2 output.
func FileStatuses(path string) ([]FileStatus, error) {
	ctx, cancel := context.WithTimeout(context.Background(), fetchTimeout)
	output, err := gitOutputBytes(ctx, path, "status", "--porcelain=v2", "-z")
	cancel()
	if err != nil {
		return nil, fmt.Errorf("read worktree status: %w", err)
	}
	return parsePorcelainStatus(output)
}

func parsePorcelainStatus(output []byte) ([]FileStatus, error) {
	records := bytes.Split(output, []byte{0})
	entries := make([]FileStatus, 0, len(records))
	for i := 0; i < len(records); i++ {
		record := string(records[i])
		if record == "" {
			continue
		}

		var entry FileStatus
		var err error
		switch record[0] {
		case '1':
			entry, err = parseOrdinaryStatus(record)
		case '2':
			if i+1 >= len(records) {
				return nil, fmt.Errorf("parse git status record %q: missing original path", record)
			}
			entry, err = parseRenameStatus(record, string(records[i+1]))
			i++
		case 'u':
			entry, err = parseUnmergedStatus(record)
		case '?':
			if len(record) < 3 {
				return nil, fmt.Errorf("parse git status record %q: missing path", record)
			}
			entry = FileStatus{Path: escapeStatusPath(record[2:]), Staging: "?", Worktree: "?"}
		case '!':
			continue
		default:
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("parse git status record %q: %w", record, err)
		}
		entries = append(entries, entry)
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Path < entries[j].Path
	})
	return entries, nil
}

func parseOrdinaryStatus(record string) (FileStatus, error) {
	xy, path, err := splitStatusRecord(record, 9)
	if err != nil {
		return FileStatus{}, err
	}
	return statusFromXY(path, xy), nil
}

func parseRenameStatus(record, originalPath string) (FileStatus, error) {
	xy, path, err := splitStatusRecord(record, 10)
	if err != nil {
		return FileStatus{}, err
	}
	entry := statusFromXY(path, xy)
	entry.Path = escapeStatusPath(originalPath + " → " + path)
	return entry, nil
}

func parseUnmergedStatus(record string) (FileStatus, error) {
	_, path, err := splitStatusRecord(record, 11)
	if err != nil {
		return FileStatus{}, err
	}
	return FileStatus{Path: escapeStatusPath(path), Staging: "=", Worktree: "="}, nil
}

func splitStatusRecord(record string, fieldCount int) (string, string, error) {
	fields := strings.SplitN(record, " ", fieldCount)
	if len(fields) != fieldCount || len(fields[1]) != 2 || fields[fieldCount-1] == "" {
		return "", "", fmt.Errorf("invalid porcelain-v2 record")
	}
	return fields[1], fields[fieldCount-1], nil
}

func statusFromXY(path, xy string) FileStatus {
	return FileStatus{
		Path:     escapeStatusPath(path),
		Staging:  stagingSymbol(xy[0]),
		Worktree: worktreeSymbol(xy[1]),
	}
}

func stagingSymbol(code byte) string {
	switch code {
	case '?':
		return "?"
	case 'A', 'M', 'C', 'T':
		return "+"
	case 'D':
		return "✘"
	case 'R':
		return "»"
	case 'U':
		return "="
	default:
		return " "
	}
}

func worktreeSymbol(code byte) string {
	switch code {
	case '?':
		return "?"
	case 'M', 'A', 'T':
		return "!"
	case 'D':
		return "✘"
	case 'R':
		return "»"
	case 'U':
		return "="
	default:
		return " "
	}
}

func escapeStatusPath(path string) string {
	return strings.NewReplacer("\n", "\\n", "\r", "\\r").Replace(path)
}
