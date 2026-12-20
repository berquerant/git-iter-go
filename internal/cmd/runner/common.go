package runner

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/berquerant/git-iter-go/internal/config"
	"github.com/berquerant/git-iter-go/internal/executor"
	"github.com/berquerant/git-iter-go/internal/output"
	iterRunner "github.com/berquerant/git-iter-go/internal/runner"
)

const (
	outModeMarkdown = "markdown"
	outModeMD       = "md"
	outModeJSON     = "json"
)

func formatCommandTitle(subcmd, reposRoot string, command []string) string {
	var parts []string
	if reposRoot != "" {
		parts = append(parts, fmt.Sprintf("root = %s", reposRoot))
	}
	if len(command) > 0 {
		parts = append(parts, fmt.Sprintf("command = %s", strings.Join(command, " ")))
	}
	if len(parts) > 0 {
		return fmt.Sprintf("%s: %s", subcmd, strings.Join(parts, ", "))
	}
	return subcmd
}

func buildOutputTasks(paths []string, reposRoot string, command []string, r iterRunner.Runner) []output.Task {
	return buildOutputTasksWithRunner(paths, reposRoot, command, func(_ string) iterRunner.Runner {
		return r
	})
}

func buildOutputTasksWithRunner(
	paths []string,
	reposRoot string,
	command []string,
	runnerFunc func(path string) iterRunner.Runner,
) []output.Task {
	tasks := make([]output.Task, len(paths))
	for i, p := range paths {
		tasks[i] = output.Task{
			RepoAbsPath: p,
			ReposRoot:   reposRoot,
			Dir:         p,
			Command:     command,
			Runner:      runnerFunc(p),
		}
	}
	return tasks
}

func runCommandOnPaths(
	ctx context.Context,
	cfg *config.Config,
	outMode, subcmd string,
	paths, command []string,
	r iterRunner.Runner,
	stdout, stderr io.Writer,
) error {
	switch outMode {
	case outModeMarkdown, outModeMD:
		tasks := buildOutputTasks(paths, cfg.ReposRoot, command, r)
		title := formatCommandTitle(subcmd, cfg.ReposRoot, command)
		return (&output.MarkdownExecutor{
			Title:       title,
			MaxProcs:    cfg.MaxProcs,
			FailFast:    cfg.FailFast,
			Timeout:     cfg.Timeout,
			HeaderLevel: cfg.MarkdownHeaderLevel,
			Out:         stdout,
		}).Run(ctx, tasks)

	case outModeJSON:
		tasks := buildOutputTasks(paths, cfg.ReposRoot, command, r)
		return (&output.JSONLExecutor{
			MaxProcs: cfg.MaxProcs,
			FailFast: cfg.FailFast,
			Timeout:  cfg.Timeout,
			Out:      stdout,
		}).Run(ctx, tasks)

	default: // "text"
		tasks := make([]executor.Task, len(paths))
		for i, p := range paths {
			tasks[i] = executor.Task{Dir: p, Command: command}
		}
		err := (&executor.Executor{
			Runner:   r,
			MaxProcs: cfg.MaxProcs,
			FailFast: cfg.FailFast,
			Timeout:  cfg.Timeout,
			Stdout:   stdout,
			Stderr:   stderr,
		}).Run(ctx, tasks)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if cfg.FailFast {
			return err
		}
		return nil
	}
}

// runPathPrefixText is the common text-mode execution logic for grep and ls-files.
func runPathPrefixText(
	ctx context.Context,
	maxProcs int,
	failFast, absPath bool,
	timeout time.Duration,
	reposRoot string,
	paths, cmd []string,
	innerRunner iterRunner.Runner,
	stdout, stderr io.Writer,
) error {
	tasks := make([]executor.Task, len(paths))
	for i, p := range paths {
		tasks[i] = executor.Task{
			Dir:     p,
			Command: cmd,
			Runner: &iterRunner.PathPrefixRunner{
				Inner:    innerRunner,
				RepoPath: p,
				AbsPath:  absPath,
				Root:     reposRoot,
			},
		}
	}
	err := (&executor.Executor{
		MaxProcs: maxProcs,
		FailFast: failFast,
		Timeout:  timeout,
		Stdout:   stdout,
		Stderr:   stderr,
	}).Run(ctx, tasks)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if failFast {
		return err
	}
	return nil
}
