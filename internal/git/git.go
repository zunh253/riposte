// Package git finds out which repository and branch you're in.
package git

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/zunh253/riposte/internal/program"
	"github.com/zunh253/riposte/internal/pull"
)

// Checkout is the folder that the program runs in.
type Checkout struct {
	Run program.Runner
}

// Origin returns the repository that a folder was cloned from.
func (c Checkout) Origin(ctx context.Context, folder string) (pull.Repository, error) {
	remote, err := c.Run(ctx, "git", "-C", folder, "remote", "get-url", "origin")
	if err != nil {
		return pull.Repository{}, err
	}
	return pull.ParseRemote(string(remote))
}

// Current returns the repository behind origin and the branch that's checked out.
func (c Checkout) Current(ctx context.Context) (pull.Repository, string, error) {
	repository, err := c.Origin(ctx, ".")
	if err != nil {
		return pull.Repository{}, "", fmt.Errorf("find the pull request of this folder: %w", err)
	}
	branch, err := c.Run(ctx, "git", "branch", "--show-current")
	if err != nil {
		return pull.Repository{}, "", fmt.Errorf("find the current branch: %w", err)
	}
	name := strings.TrimSpace(string(branch))
	if name == "" {
		return pull.Repository{}, "", errors.New("no branch is checked out here: pass the pull request")
	}
	return repository, name, nil
}
