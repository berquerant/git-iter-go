package tool

import (
	"context"
	"fmt"

	"github.com/berquerant/git-iter-go/internal/config"
	"github.com/berquerant/git-iter-go/internal/git"
	"github.com/berquerant/git-iter-go/internal/output"
	"github.com/berquerant/git-iter-go/internal/runner"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type gitCommandToolParams struct {
	Discovery   RepoDiscoveryInput
	Status      RepoStatusFilterInput
	Exec        ProcessExecInput
	validate    func() error
	commandFunc func(g *git.Command) []string
	runnerFunc  func(path, root string) runner.Runner
}

func executeGitCommandTool(ctx context.Context, cfg *config.Config, p gitCommandToolParams) ([]output.Result, error) {
	if p.validate != nil {
		if err := p.validate(); err != nil {
			return nil, err
		}
	}
	finder, root, err := buildFinder(cfg, finderParams{
		Discovery: p.Discovery,
		Status:    p.Status,
	})
	if err != nil {
		return nil, err
	}

	paths, err := finder.Find(ctx)
	if err != nil {
		return nil, fmt.Errorf("find repositories: %w", err)
	}

	timeout, err := resolveTimeout(p.Exec.Timeout, cfg)
	if err != nil {
		return nil, err
	}

	g := git.New(cfg.GitCommandOrFallback(), nil)
	cmd := p.commandFunc(g)

	var tasks []output.Task
	if p.runnerFunc != nil {
		tasks = make([]output.Task, len(paths))
		for i, path := range paths {
			tasks[i] = output.Task{
				RepoAbsPath: path,
				ReposRoot:   root,
				Dir:         path,
				Command:     cmd,
				Runner:      p.runnerFunc(path, root),
			}
		}
	} else {
		tasks = buildProcessTasks(paths, root, cmd)
	}
	return executeTasksCollect(ctx, tasks, resolveProcs(p.Exec.MaxProcs, cfg), timeout)
}

func readOnlyToolAnnotations() *mcpsdk.ToolAnnotations {
	return &mcpsdk.ToolAnnotations{
		ReadOnlyHint:   true,
		IdempotentHint: true,
		OpenWorldHint:  new(false),
	}
}

func registerGitCmdTool[I any, O any](
	server *mcpsdk.Server,
	cfg *config.Config,
	name string,
	description string,
	toParams func(in I) gitCommandToolParams,
	toOutput func(results []output.Result) O,
) {
	addTool(server, &mcpsdk.Tool{
		Name:        name,
		Description: description,
		Annotations: readOnlyToolAnnotations(),
	}, func(
		ctx context.Context,
		_ *mcpsdk.CallToolRequest,
		in I,
	) (*mcpsdk.CallToolResult, O, error) {
		results, err := executeGitCommandTool(ctx, cfg, toParams(in))
		if err != nil {
			var zero O
			return nil, zero, err
		}
		return nil, toOutput(results), nil
	})
}
