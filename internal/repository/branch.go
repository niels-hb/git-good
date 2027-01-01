package repository

import (
	"fmt"
	"sort"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

// Branches returns the repository's local branch names in alphabetical order.
func Branches(path string) ([]string, error) {
	repo, err := git.PlainOpen(path)
	if err != nil {
		return nil, fmt.Errorf("open repository: %w", err)
	}
	iterator, err := repo.Branches()
	if err != nil {
		return nil, fmt.Errorf("list branches: %w", err)
	}
	defer iterator.Close()

	var branches []string
	err = iterator.ForEach(func(reference *plumbing.Reference) error {
		branches = append(branches, reference.Name().Short())
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list branches: %w", err)
	}
	sort.Strings(branches)
	return branches, nil
}

// SwitchBranch checks out an existing local branch without discarding local
// changes and returns refreshed repository information.
func SwitchBranch(path, branch string) (Info, error) {
	repo, err := git.PlainOpen(path)
	if err != nil {
		return Info{Path: path}, fmt.Errorf("open repository: %w", err)
	}
	worktree, err := repo.Worktree()
	if err != nil {
		return Info{Path: path}, fmt.Errorf("open worktree: %w", err)
	}

	err = worktree.Checkout(&git.CheckoutOptions{
		Branch: plumbing.NewBranchReferenceName(branch),
	})
	if err != nil {
		return Info{Path: path}, fmt.Errorf("switch to branch %s: %w", branch, err)
	}
	return Inspect(path), nil
}
