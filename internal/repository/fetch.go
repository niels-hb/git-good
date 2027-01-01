package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/transport"
	gitssh "github.com/go-git/go-git/v5/plumbing/transport/ssh"
	"golang.org/x/crypto/ssh"
)

const fetchTimeout = 10 * time.Second

// Fetch fetches the default origin remote for each path concurrently. Each
// result includes fresh branch and status information from local tracking refs.
func Fetch(paths []string, workerCount int) <-chan Result {
	return run(paths, workerCount, func(path string) (Info, error) {
		err := fetch(path)
		if err != nil {
			err = fmt.Errorf("%s: %w", path, err)
		}
		return Inspect(path), err
	})
}

func fetch(path string) error {
	return fetchWithTimeout(path, fetchTimeout)
}

func fetchWithTimeout(path string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	err := awaitOperation(ctx, func() error {
		repo, err := git.PlainOpen(path)
		if err != nil {
			return fmt.Errorf("open repository: %w", err)
		}
		options, err := fetchOptions(repo, timeout)
		if err != nil {
			return fmt.Errorf("configure fetch: %w", err)
		}
		return repo.FetchContext(ctx, &options)
	})
	if errors.Is(err, git.NoErrAlreadyUpToDate) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("fetch origin: %w", err)
	}
	return nil
}

func awaitOperation(ctx context.Context, fetch func() error) error {
	result := make(chan error, 1)
	go func() {
		result <- fetch()
	}()

	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func fetchOptions(repo *git.Repository, timeout time.Duration) (git.FetchOptions, error) {
	options := git.FetchOptions{}
	remote, err := repo.Remote(git.DefaultRemoteName)
	if err != nil {
		return options, err
	}
	if len(remote.Config().URLs) == 0 {
		return options, nil
	}

	endpoint, err := transport.NewEndpoint(remote.Config().URLs[0])
	if err != nil {
		return options, err
	}
	if endpoint.Protocol != "ssh" {
		return options, nil
	}

	auth, err := gitssh.NewSSHAgentAuth(endpoint.User)
	if err != nil {
		return options, err
	}
	options.Auth = timeoutAuthMethod{AuthMethod: auth, timeout: timeout}
	return options, nil
}

type timeoutAuthMethod struct {
	gitssh.AuthMethod
	timeout time.Duration
}

func (a timeoutAuthMethod) ClientConfig() (*ssh.ClientConfig, error) {
	config, err := a.AuthMethod.ClientConfig()
	if err != nil {
		return nil, err
	}
	config.Timeout = a.timeout
	return config, nil
}
