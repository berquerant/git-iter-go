package tool_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/berquerant/git-iter-go/internal/config"
	"github.com/berquerant/git-iter-go/internal/mcp/tool"
	"github.com/berquerant/git-iter-go/testutil"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRegisterGet(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	existing := testutil.MakeGitRepo(t, root, filepath.Join("github.com", "org", "repo1"))
	outside := t.TempDir()

	cfg := &config.Config{
		ReposRoot:  root,
		GitCommand: "false", // force clone failures to be deterministic and offline
	}

	server := mcpsdk.NewServer(&mcpsdk.Implementation{Name: "test-server", Version: "v1.0.0"}, nil)
	tool.RegisterGet(server, cfg)

	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test-client", Version: "v1.0.0"}, nil)
	t1, t2 := mcpsdk.NewInMemoryTransports()
	ctx := context.Background()

	serverSession, err := server.Connect(ctx, t1, nil)
	require.NoError(t, err)
	defer func() { _ = serverSession.Close() }()

	clientSession, err := client.Connect(ctx, t2, nil)
	require.NoError(t, err)
	defer func() { _ = clientSession.Close() }()

	t.Run("list mode when uri omitted", func(t *testing.T) {
		res, err := clientSession.CallTool(ctx, &mcpsdk.CallToolParams{
			Name:      "git_iter_get",
			Arguments: map[string]any{"patterns": []string{"repo1"}},
		})
		require.NoError(t, err)
		require.False(t, res.IsError)

		data, err := json.Marshal(res.StructuredContent)
		require.NoError(t, err)
		var out tool.GetToolOutput
		require.NoError(t, json.Unmarshal(data, &out))
		require.Len(t, out.Repositories, 1)
		assert.Equal(t, existing, out.Repositories[0].RepoAbsPath)
	})

	t.Run("existing repository resolves without cloning", func(t *testing.T) {
		res, err := clientSession.CallTool(ctx, &mcpsdk.CallToolParams{
			Name:      "git_iter_get",
			Arguments: map[string]any{"uri": "https://github.com/org/repo1.git"},
		})
		require.NoError(t, err)
		require.False(t, res.IsError)

		data, err := json.Marshal(res.StructuredContent)
		require.NoError(t, err)
		var out tool.GetToolOutput
		require.NoError(t, json.Unmarshal(data, &out))
		require.Len(t, out.Repositories, 1)
		assert.Equal(t, existing, out.Repositories[0].RepoAbsPath)
	})

	t.Run("invalid timeout returns error", func(t *testing.T) {
		res, err := clientSession.CallTool(ctx, &mcpsdk.CallToolParams{
			Name: "git_iter_get",
			Arguments: map[string]any{
				"uri":     "https://github.com/org/repo1.git",
				"timeout": "not-a-duration",
			},
		})
		require.NoError(t, err)
		assert.True(t, res.IsError)
	})

	t.Run("repos_root outside configured root returns error", func(t *testing.T) {
		res, err := clientSession.CallTool(ctx, &mcpsdk.CallToolParams{
			Name: "git_iter_get",
			Arguments: map[string]any{
				"repos_root": outside,
				"uri":        "https://github.com/org/repo1.git",
			},
		})
		require.NoError(t, err)
		assert.True(t, res.IsError)
	})

	t.Run("clone failure returns error", func(t *testing.T) {
		res, err := clientSession.CallTool(ctx, &mcpsdk.CallToolParams{
			Name:      "git_iter_get",
			Arguments: map[string]any{"uri": "https://github.com/org/missing.git"},
		})
		require.NoError(t, err)
		assert.True(t, res.IsError)
	})
}
