package tool

import (
	"fmt"

	"github.com/berquerant/git-iter-go/internal/config"
	"github.com/berquerant/git-iter-go/internal/git"
	"github.com/berquerant/git-iter-go/internal/output"
	"github.com/berquerant/git-iter-go/internal/runner"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// GrepToolInput defines parameters for git_iter_grep tool.
type GrepToolInput struct {
	GrepArgs []string `json:"grep_args" jsonschema:"arguments passed to git grep (patterns, flags)"`
	AbsPath  bool     `json:"abs_path,omitempty" jsonschema:"show absolute paths instead of relative in grep results"`
	RepoDiscoveryInput
	ProcessExecInput
}

// GrepToolOutput defines output for git_iter_grep tool.
type GrepToolOutput struct {
	Results []output.Result `json:"results" jsonschema:"grep results per repository"`
}

// RegisterGrep registers the git_iter_grep tool on the given MCP server.
func RegisterGrep(server *mcpsdk.Server, cfg *config.Config) {
	registerGitCmdTool(
		server,
		cfg,
		"git_iter_grep",
		"Run git grep across matching repositories with prefixed output paths",
		func(in GrepToolInput) gitCommandToolParams {
			return gitCommandToolParams{
				Discovery: in.RepoDiscoveryInput,
				Exec:      in.ProcessExecInput,
				validate: func() error {
					if len(in.GrepArgs) == 0 {
						return fmt.Errorf("grep_args is required")
					}
					return validateGrepArgs(in.GrepArgs)
				},
				commandFunc: func(g *git.Command) []string {
					return g.GrepCmd(in.GrepArgs...)
				},
				runnerFunc: func(path, root string) runner.Runner {
					return &runner.GrepRunner{
						Inner:    runner.ProcessRunner{},
						RepoPath: path,
						AbsPath:  in.AbsPath,
						Root:     root,
					}
				},
			}
		},
		func(results []output.Result) GrepToolOutput {
			return GrepToolOutput{Results: results}
		},
	)
}
