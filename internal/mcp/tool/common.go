package tool

import (
	"context"
	"fmt"
	"time"

	"github.com/berquerant/git-iter-go/internal/config"
	"github.com/berquerant/git-iter-go/internal/output"
	"github.com/berquerant/git-iter-go/internal/repo"
	"github.com/berquerant/git-iter-go/internal/runner"
)

// ErrConflictingFilterFlags is returned when both dirty_only and clean_only are set.
var ErrConflictingFilterFlags = repo.ErrConflictingFilterFlags

// ErrConflictingBranchFlags is returned when both default_branch_only and not_default_branch_only are set.
var ErrConflictingBranchFlags = repo.ErrConflictingBranchFlags

// RepoDiscoveryInput defines common parameters for discovering and filtering git repositories.
type RepoDiscoveryInput struct {
	Patterns             []string `json:"patterns,omitempty" jsonschema:"repository path filter regular expressions"`
	ReposRoot            string   `json:"repos_root,omitempty" jsonschema:"root directory to scan for repositories"`
	Sort                 bool     `json:"sort,omitempty" jsonschema:"sort repository paths in ascending order"`
	SortReverse          bool     `json:"sort_reverse,omitempty" jsonschema:"sort repository paths in descending order"`
	Limit                int      `json:"limit,omitempty" jsonschema:"limit number of processed repositories"`
	DefaultBranchOnly    bool     `json:"default_branch_only,omitempty" jsonschema:"only include repositories whose current branch is the default branch"`
	NotDefaultBranchOnly bool     `json:"not_default_branch_only,omitempty" jsonschema:"only include repositories whose current branch is not the default branch"`
	Branch               string   `json:"branch,omitempty" jsonschema:"filter repositories by current branch regex"`
	RemoteURL            string   `json:"remote_url,omitempty" jsonschema:"filter repositories by origin remote URL regex"`
}

// RepoStatusFilterInput defines dirty/clean status filters for git status and git diff.
type RepoStatusFilterInput struct {
	DirtyOnly bool `json:"dirty_only,omitempty" jsonschema:"only run in repositories with uncommitted changes"`
	CleanOnly bool `json:"clean_only,omitempty" jsonschema:"only run in repositories without uncommitted changes"`
}

// ProcessExecInput defines process execution control parameters.
type ProcessExecInput struct {
	MaxProcs int    `json:"max_procs,omitempty" jsonschema:"maximum parallel processes (default 1)"`
	Timeout  string `json:"timeout,omitempty" jsonschema:"per-process execution timeout (e.g. 5s, 1m)"`
}

type finderParams struct {
	Discovery RepoDiscoveryInput
	Status    RepoStatusFilterInput
}

func buildFinder(cfg *config.Config, p finderParams) (repo.Finder, string, error) {
	root, listRepos, err := resolveReposRoot(cfg, p.Discovery.ReposRoot)
	if err != nil {
		return nil, "", err
	}

	base := repo.NewFinder(root, listRepos)
	finder, err := buildFinderFromBase(base, cfg, p)
	if err != nil {
		return nil, "", err
	}
	return finder, root, nil
}

func buildFinderFromBase(base repo.Finder, cfg *config.Config, p finderParams) (repo.Finder, error) {
	dirtyOnly, cleanOnly := p.Status.DirtyOnly, p.Status.CleanOnly
	if !dirtyOnly && !cleanOnly && cfg != nil {
		dirtyOnly, cleanOnly = cfg.DirtyOnly, cfg.CleanOnly
	}
	defaultOnly, notDefaultOnly := p.Discovery.DefaultBranchOnly, p.Discovery.NotDefaultBranchOnly
	if !defaultOnly && !notDefaultOnly && cfg != nil {
		defaultOnly, notDefaultOnly = cfg.DefaultBranchOnly, cfg.NotDefaultBranchOnly
	}
	sortAsc, sortDesc := p.Discovery.Sort, p.Discovery.SortReverse
	if !sortAsc && !sortDesc && cfg != nil {
		sortAsc, sortDesc = cfg.Sort, cfg.SortReverse
	}
	limit := p.Discovery.Limit
	if limit <= 0 && cfg != nil {
		limit = cfg.Limit
	}
	branch := p.Discovery.Branch
	if branch == "" && cfg != nil {
		branch = cfg.Branch
	}
	remoteURL := p.Discovery.RemoteURL
	if remoteURL == "" && cfg != nil {
		remoteURL = cfg.RemoteURL
	}

	return repo.BuildFinder(repo.FinderOptions{
		Base:                 base,
		Patterns:             p.Discovery.Patterns,
		Sort:                 sortAsc,
		SortReverse:          sortDesc,
		Limit:                limit,
		DirtyOnly:            dirtyOnly,
		CleanOnly:            cleanOnly,
		DefaultBranchOnly:    defaultOnly,
		NotDefaultBranchOnly: notDefaultOnly,
		Branch:               branch,
		RemoteURL:            remoteURL,
		GitCommand:           cfg.GitCommandOrFallback(),
	})
}

func resolveProcs(inMaxProcs int, cfg *config.Config) int {
	if inMaxProcs >= 1 {
		return inMaxProcs
	}
	if cfg != nil && cfg.MaxProcs > 0 {
		return cfg.MaxProcs
	}
	return 1
}

func resolveTimeout(inTimeout string, cfg *config.Config) (time.Duration, error) {
	if inTimeout != "" {
		timeout, err := time.ParseDuration(inTimeout)
		if err != nil {
			return 0, fmt.Errorf("invalid timeout %q: %w", inTimeout, err)
		}
		return timeout, nil
	}
	if cfg != nil {
		return cfg.Timeout, nil
	}
	return 0, nil
}

func withResolvedTimeout(ctx context.Context, inTimeout string, cfg *config.Config) (context.Context, context.CancelFunc, error) {
	timeout, err := resolveTimeout(inTimeout, cfg)
	if err != nil {
		return nil, nil, err
	}
	if timeout > 0 {
		runCtx, cancel := context.WithTimeout(ctx, timeout)
		return runCtx, cancel, nil
	}
	return ctx, func() {}, nil
}

func toRepoResult(root, absPath string) output.RepoResult {
	return output.RepoResult{
		RepoAbsPath: absPath,
		RepoRelPath: output.RelPath(root, absPath),
	}
}

func toRepoResults(root string, paths []string) []output.RepoResult {
	res := make([]output.RepoResult, len(paths))
	for i, p := range paths {
		res[i] = toRepoResult(root, p)
	}
	return res
}

func buildProcessTasks(paths []string, root string, command []string) []output.Task {
	tasks := make([]output.Task, len(paths))
	for i, p := range paths {
		tasks[i] = output.Task{
			RepoAbsPath: p,
			ReposRoot:   root,
			Dir:         p,
			Command:     command,
			Runner:      runner.ProcessRunner{},
		}
	}
	return tasks
}

// executeTasksCollect runs tasks concurrently and collects Results in-memory.
func executeTasksCollect(
	ctx context.Context,
	tasks []output.Task,
	maxProcs int,
	timeout time.Duration,
) ([]output.Result, error) {
	if len(tasks) == 0 {
		return []output.Result{}, nil
	}

	results := make([]output.Result, 0, len(tasks))
	if err := output.ExecuteTasksCore(ctx, tasks, maxProcs, timeout, false, func(res output.Result) error {
		results = append(results, res)
		return nil
	}); err != nil {
		return nil, err
	}
	return results, nil
}
