package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	git "github.com/go-git/go-git/v5"
)

// PullOptions controls pull behavior for a batch of repositories.
type PullOptions struct {
	AutoStash bool
}

// Pull pulls without auto-stash. Local changes are not forcefully discarded.
func Pull(paths []string, workerCount int) <-chan Result {
	return PullWithOptions(paths, workerCount, PullOptions{})
}

// PullWithOptions pulls the default origin remote for each path concurrently
// and returns refreshed repository information.
func PullWithOptions(paths []string, workerCount int, options PullOptions) <-chan Result {
	return run(paths, workerCount, func(path string) (Info, error) {
		err := pullWithOptions(path, fetchTimeout, options.AutoStash)
		if err != nil {
			err = fmt.Errorf("%s: %w", path, err)
		}
		return Inspect(path), err
	})
}

func pullWithOptions(path string, timeout time.Duration, autoStash bool) error {
	if autoStash {
		return pullWithAutoStash(path, timeout)
	}
	return pullWithTimeout(path, timeout)
}

func pullWithAutoStash(path string, timeout time.Duration) error {
	dirty, err := worktreeDirty(path)
	if err != nil {
		return err
	}
	if !dirty {
		return pullWithTimeout(path, timeout)
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	output, err := gitOutput(ctx, path, "stash", "push", "--include-untracked", "--message", "git-good auto-stash")
	cancel()
	if err != nil {
		return fmt.Errorf("create auto-stash: %w", err)
	}
	if strings.Contains(output, "No local changes to save") {
		return pullWithTimeout(path, timeout)
	}

	pullErr := pullWithTimeout(path, timeout)
	if errors.Is(pullErr, context.DeadlineExceeded) {
		return errors.Join(pullErr, errors.New("auto-stash was left in place because pull timed out"))
	}
	popContext, popCancel := context.WithTimeout(context.Background(), timeout)
	_, restoreErr := gitOutput(popContext, path, "stash", "pop")
	popCancel()
	if restoreErr != nil {
		restoreErr = fmt.Errorf("restore auto-stash: %w", restoreErr)
	}
	return errors.Join(pullErr, restoreErr)
}

func worktreeDirty(path string) (bool, error) {
	files, err := FileStatuses(path)
	if err != nil {
		return false, err
	}
	return len(files) > 0, nil
}

func pullWithTimeout(path string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	err := awaitOperation(ctx, func() error {
		repo, err := git.PlainOpen(path)
		if err != nil {
			return fmt.Errorf("open repository: %w", err)
		}
		worktree, err := repo.Worktree()
		if err != nil {
			return fmt.Errorf("open worktree: %w", err)
		}
		fetchOptions, err := fetchOptions(repo, timeout)
		if err != nil {
			return fmt.Errorf("configure pull: %w", err)
		}
		return worktree.PullContext(ctx, &git.PullOptions{Auth: fetchOptions.Auth})
	})
	if errors.Is(err, git.NoErrAlreadyUpToDate) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("pull origin: %w", err)
	}
	return nil
}
