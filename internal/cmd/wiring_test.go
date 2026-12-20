package cmd_test

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/berquerant/git-iter-go/internal/cmd"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func initTrackedGitRepo(t *testing.T, root, name string) string {
	t.Helper()
	dir := filepath.Join(root, name)
	require.NoError(t, os.MkdirAll(dir, 0o755))

	run := func(args ...string) {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = dir
		c.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		out, err := c.CombinedOutput()
		require.NoError(t, err, "git %v failed: %s", args, string(out))
	}

	run("init")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "hello.txt"), []byte("hello world\n"), 0o644))
	run("add", "hello.txt")
	run("commit", "-m", "init")
	return dir
}

func TestSubcommandWiring(t *testing.T) {
	// Not parallel because PersistentPreRunE calls slog.SetDefault.
	root := t.TempDir()
	repo1 := initTrackedGitRepo(t, root, "repo1")

	tests := []struct {
		name         string
		args         []string
		stdin        string
		wantContains string
	}{
		{
			name:         "version",
			args:         []string{"version"},
			wantContains: "Version:",
		},
		{
			name:         "do",
			args:         []string{"-r", root, "do", "repo1", "--", "echo", "wired"},
			wantContains: "wired",
		},
		{
			name:         "grep",
			args:         []string{"-r", root, "grep", "repo1", "--", "-n", "hello"},
			wantContains: "repo1/hello.txt:1:hello world",
		},
		{
			name:         "ls-files with --show-abs-path",
			args:         []string{"-r", root, "ls-files", "--show-abs-path", "repo1"},
			wantContains: filepath.Join(repo1, "hello.txt"),
		},
		{
			name:         "status",
			args:         []string{"-r", root, "status", "repo1"},
			wantContains: "",
		},
		{
			name:         "diff",
			args:         []string{"-r", root, "diff", "repo1"},
			wantContains: "",
		},
		{
			name:         "read with --",
			args:         []string{"read", "--", "echo", "from-stdin"},
			stdin:        repo1 + "\n",
			wantContains: "from-stdin",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			c := cmd.NewRootCmd()
			c.SetOut(&stdout)
			c.SetErr(&stderr)
			if tc.stdin != "" {
				c.SetIn(strings.NewReader(tc.stdin))
			}
			c.SetArgs(tc.args)
			require.NoError(t, c.ExecuteContext(context.Background()))
			if tc.wantContains != "" {
				assert.Contains(t, stdout.String(), tc.wantContains)
			}
		})
	}
}
