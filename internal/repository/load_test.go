package repository

import "testing"

func TestLoadPreservesResultIndexes(t *testing.T) {
	paths := []string{"first", "second", "third"}
	results := Load(paths, 2)

	seen := make(map[int]bool, len(paths))
	for result := range results {
		if result.Index < 0 || result.Index >= len(paths) {
			t.Fatalf("result index %d is out of range", result.Index)
		}
		if result.Info.Path != paths[result.Index] {
			t.Errorf("result %d path = %q, want %q", result.Index, result.Info.Path, paths[result.Index])
		}
		if result.Info.Err == nil {
			t.Errorf("result %d error = nil, want invalid repository error", result.Index)
		}
		seen[result.Index] = true
	}

	if len(seen) != len(paths) {
		t.Fatalf("received %d results, want %d", len(seen), len(paths))
	}
}
