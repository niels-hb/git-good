package repository

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

func gitOutput(ctx context.Context, path string, args ...string) (string, error) {
	output, err := gitOutputBytes(ctx, path, args...)
	return strings.TrimSpace(string(output)), err
}

func gitOutputBytes(ctx context.Context, path string, args ...string) ([]byte, error) {
	command := exec.CommandContext(ctx, "git", args...)
	command.Dir = path
	output, err := command.CombinedOutput()
	if err == nil {
		return output, nil
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		err = ctxErr
	}
	text := strings.TrimSpace(string(output))
	if text != "" {
		return output, fmt.Errorf("git %s: %w\n%s", strings.Join(args, " "), err, text)
	}
	return output, fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
}
