package repository

import (
	"errors"
	"fmt"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

const stashReference = plumbing.ReferenceName("refs/stash")

// Info is the repository data displayed by the UI.
type Info struct {
	Path   string
	Branch string
	Status string
	Err    error
}

// Inspect reads a worktree's current branch and local Git status. It never
// contacts a remote; ahead and behind counts use the existing tracking refs.
func Inspect(path string) Info {
	info := Info{Path: path}

	repo, err := git.PlainOpen(path)
	if err != nil {
		return withError(info, fmt.Errorf("open repository: %w", err))
	}

	info.Branch, err = currentBranch(repo)
	if err != nil {
		return withError(info, fmt.Errorf("read current branch: %w", err))
	}

	files, err := FileStatuses(path)
	if err != nil {
		return withError(info, err)
	}

	status := summarizeFiles(files)
	status.Stashed, err = hasStash(repo)
	if err != nil {
		return withError(info, fmt.Errorf("read stash: %w", err))
	}
	status.Ahead, status.Behind, err = upstreamStatus(repo, info.Branch)
	if err != nil {
		return withError(info, fmt.Errorf("read upstream status: %w", err))
	}

	info.Status = status.String()
	return info
}

func withError(info Info, err error) Info {
	info.Err = err
	info.Status = "error"
	if info.Branch == "" {
		info.Branch = "—"
	}
	return info
}

func currentBranch(repo *git.Repository) (string, error) {
	head, err := repo.Reference(plumbing.HEAD, false)
	if err != nil {
		return "", err
	}
	if head.Type() != plumbing.SymbolicReference {
		return "HEAD", nil
	}
	return head.Target().Short(), nil
}

func hasStash(repo *git.Repository) (bool, error) {
	_, err := repo.Reference(stashReference, false)
	if errors.Is(err, plumbing.ErrReferenceNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func upstreamStatus(repo *git.Repository, branch string) (ahead, behind int, err error) {
	if branch == "HEAD" {
		return 0, 0, nil
	}

	config, err := repo.Config()
	if err != nil {
		return 0, 0, err
	}
	branchConfig, ok := config.Branches[branch]
	if !ok || branchConfig.Remote == "" || branchConfig.Merge == "" {
		return 0, 0, nil
	}

	local, err := repo.Reference(plumbing.NewBranchReferenceName(branch), true)
	if errors.Is(err, plumbing.ErrReferenceNotFound) {
		return 0, 0, nil
	}
	if err != nil {
		return 0, 0, err
	}

	upstreamName := branchConfig.Merge
	if branchConfig.Remote != "." {
		upstreamName = plumbing.NewRemoteReferenceName(
			branchConfig.Remote,
			branchConfig.Merge.Short(),
		)
	}
	upstream, err := repo.Reference(upstreamName, true)
	if errors.Is(err, plumbing.ErrReferenceNotFound) {
		return 0, 0, nil
	}
	if err != nil {
		return 0, 0, err
	}

	return aheadBehind(repo, local.Hash(), upstream.Hash())
}

func aheadBehind(repo *git.Repository, local, upstream plumbing.Hash) (int, int, error) {
	if local == upstream {
		return 0, 0, nil
	}

	localCommits, err := reachableCommits(repo, local)
	if err != nil {
		return 0, 0, err
	}
	upstreamCommits, err := reachableCommits(repo, upstream)
	if err != nil {
		return 0, 0, err
	}

	ahead := countMissing(localCommits, upstreamCommits)
	behind := countMissing(upstreamCommits, localCommits)
	return ahead, behind, nil
}

func reachableCommits(repo *git.Repository, hash plumbing.Hash) (map[plumbing.Hash]struct{}, error) {
	commit, err := repo.CommitObject(hash)
	if err != nil {
		return nil, err
	}

	commits := make(map[plumbing.Hash]struct{})
	iterator := object.NewCommitPreorderIter(commit, nil, nil)
	defer iterator.Close()

	err = iterator.ForEach(func(commit *object.Commit) error {
		commits[commit.Hash] = struct{}{}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return commits, nil
}

func countMissing(commits, other map[plumbing.Hash]struct{}) int {
	count := 0
	for hash := range commits {
		if _, ok := other[hash]; !ok {
			count++
		}
	}
	return count
}
