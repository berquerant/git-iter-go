package tool

import (
	"github.com/berquerant/git-iter-go/internal/config"
	"github.com/berquerant/git-iter-go/internal/git"
	"github.com/berquerant/git-iter-go/internal/output"
	"github.com/berquerant/git-iter-go/internal/runner"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// LsFilesToolInput defines parameters for git_iter_ls_files tool.
type LsFilesToolInput struct {
	LsFilesFlags []string `json:"ls_files_flags,omitempty" jsonschema:"arguments passed to git ls-files"`
	AbsPath      bool     `json:"abs_path,omitempty" jsonschema:"show absolute paths instead of relative"`
	RepoDiscoveryInput
	ProcessExecInput
}

// LsFilesToolOutput defines output for git_iter_ls_files tool.
type LsFilesToolOutput struct {
	Results []output.Result `json:"results" jsonschema:"matching files with prefixed paths"`
}

// RegisterLsFiles registers the git_iter_ls_files tool on the given MCP server.
func RegisterLsFiles(server *mcpsdk.Server, cfg *config.Config) {
	registerGitCmdTool(
		server,
		cfg,
		"git_iter_ls_files",
		"Run git ls-files across matching repositories with prefixed output paths",
		func(in LsFilesToolInput) gitCommandToolParams {
			return gitCommandToolParams{
				Discovery: in.RepoDiscoveryInput,
				Exec:      in.ProcessExecInput,
				validate: func() error {
					return validateLsFilesFlags(in.LsFilesFlags)
				},
				commandFunc: func(g *git.Command) []string {
					return g.LsFilesCmd(in.LsFilesFlags...)
				},
				runnerFunc: func(path, root string) runner.Runner {
					return &runner.PathPrefixRunner{
						Inner:    runner.ProcessRunner{},
						RepoPath: path,
						AbsPath:  in.AbsPath,
						Root:     root,
					}
				},
			}
		},
		func(results []output.Result) LsFilesToolOutput {
			return LsFilesToolOutput{Results: results}
		},
	)
}
