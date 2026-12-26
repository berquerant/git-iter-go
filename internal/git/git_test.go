package git_test

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/berquerant/git-iter-go/internal/git"
	"github.com/berquerant/git-iter-go/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeRunner struct {
	*testutil.SubcommandRunner
}

func newFakeRunner() *fakeRunner {
	return &fakeRunner{
		SubcommandRunner: testutil.NewSubcommandRunner(),
	}
}

func (f *fakeRunner) on(subcmd string, h func(cmd []string, stdout, stderr io.Writer) error) {
	f.On(subcmd, h)
}

func TestCommand_Builders(t *testing.T) {
	t.Parallel()

	c := git.New("/usr/bin/git", nil)
	assert.Equal(t, "/usr/bin/git", c.GitBin())
	assert.Equal(t, []string{"/usr/bin/git", "grep", "-H", "foo", "bar"}, c.GrepCmd("foo", "bar"))
	assert.Equal(t, []string{"/usr/bin/git", "pull", "--rebase"}, c.PullCmd("--rebase"))
	assert.Equal(t, []string{"/usr/bin/git", "fetch", "--prune"}, c.FetchCmd("--prune"))
	assert.Equal(t, []string{"/usr/bin/git", "ls-files", "-c"}, c.LsFilesCmd("-c"))
	assert.Equal(t, []string{"/usr/bin/git", "diff", "--stat"}, c.DiffCmd(true, "--stat"))
	assert.Equal(t, []string{"/usr/bin/git", "--no-pager", "diff", "--stat"}, c.DiffCmd(false, "--stat"))
	assert.Equal(t, []string{"/usr/bin/git", "status", "--short"}, c.StatusCmd())
	assert.Equal(t, []string{"/usr/bin/git", "status", "--porcelain"}, c.StatusCmd("--porcelain"))
	assert.Equal(t, []string{"/usr/bin/git", "clone", "--", "https://github.com/org/repo.git", "/repos/github.com/org/repo"}, c.CloneCmd("https://github.com/org/repo.git", "/repos/github.com/org/repo"))

	def := git.New("", nil)
	assert.Equal(t, git.DefaultCommand, def.GitBin())
}

func TestCommand_IsDirty(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		output    string
		runErr    error
		wantDirty bool
		wantErr   bool
	}{
		{
			name:      "dirty with modified file",
			output:    " M file.go\n",
			wantDirty: true,
		},
		{
			name:      "clean",
			output:    "",
			wantDirty: false,
		},
		{
			name:    "error running git status",
			runErr:  fmt.Errorf("git error"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fake := newFakeRunner()
			fake.on("status", func(_ []string, stdout, _ io.Writer) error {
				if tt.runErr != nil {
					return tt.runErr
				}
				_, _ = fmt.Fprint(stdout, tt.output)
				return nil
			})

			c := git.New("git", fake)
			dirty, err := c.IsDirty(context.Background(), "/repo")
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantDirty, dirty)
		})
	}
}

func TestCommand_CurrentBranch(t *testing.T) {
	t.Parallel()

	fake := newFakeRunner()
	fake.on("branch", func(_ []string, stdout, _ io.Writer) error {
		_, _ = fmt.Fprintln(stdout, "feat/issue-1")
		return nil
	})

	c := git.New("git", fake)
	branch, err := c.CurrentBranch(context.Background(), "/repo")
	require.NoError(t, err)
	assert.Equal(t, "feat/issue-1", branch)
	assert.Equal(t, [][]string{{"git", "branch", "--show-current"}}, fake.Calls())
}

func TestCommand_Checkout(t *testing.T) {
	t.Parallel()

	fake := newFakeRunner()
	c := git.New("git", fake)
	err := c.Checkout(context.Background(), "/repo", "main", io.Discard)
	require.NoError(t, err)
	assert.Equal(t, [][]string{{"git", "checkout", "main"}}, fake.Calls())
}

func TestCommand_ResolveDefaultBranch(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		originHead   string
		initBranch   string
		mainExists   bool
		masterExists bool
		wantBranch   string
		wantErr      bool
	}{
		{
			name:       "via origin/HEAD",
			originHead: "origin/main",
			wantBranch: "main",
		},
		{
			name:       "via init.defaultBranch",
			initBranch: "trunk",
			wantBranch: "trunk",
		},
		{
			name:       "fallback to main",
			mainExists: true,
			wantBranch: "main",
		},
		{
			name:         "fallback to master",
			masterExists: true,
			wantBranch:   "master",
		},
		{
			name:    "none exists errors",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fake := newFakeRunner()
			fake.on("symbolic-ref", func(_ []string, stdout, _ io.Writer) error {
				if tt.originHead != "" {
					_, _ = fmt.Fprintln(stdout, tt.originHead)
					return nil
				}
				return fmt.Errorf("no symbolic-ref")
			})
			fake.on("config", func(_ []string, stdout, _ io.Writer) error {
				if tt.initBranch != "" {
					_, _ = fmt.Fprintln(stdout, tt.initBranch)
					return nil
				}
				return fmt.Errorf("no config")
			})
			fake.on("show-ref", func(cmd []string, _, _ io.Writer) error {
				if slices.Contains(cmd, "refs/heads/main") && tt.mainExists {
					return nil
				}
				if slices.Contains(cmd, "refs/heads/master") && tt.masterExists {
					return nil
				}
				return fmt.Errorf("no ref")
			})

			c := git.New("git", fake)
			branch, err := c.ResolveDefaultBranch(context.Background(), "/repo")
			if tt.wantErr {
				require.ErrorIs(t, err, git.ErrDefaultBranchNotFound)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantBranch, branch)
		})
	}
}

func TestCommand_RemoteURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		output  string
		runErr  error
		wantURL string
	}{
		{
			name:    "origin remote url found",
			output:  "https://github.com/berquerant/git-iter-go.git\n",
			wantURL: "https://github.com/berquerant/git-iter-go.git",
		},
		{
			name:    "no origin remote url",
			runErr:  fmt.Errorf("fatal: No such remote 'origin'"),
			wantURL: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fake := newFakeRunner()
			fake.on("remote", func(_ []string, stdout, _ io.Writer) error {
				if tt.runErr != nil {
					return tt.runErr
				}
				_, _ = fmt.Fprint(stdout, tt.output)
				return nil
			})

			c := git.New("git", fake)
			url, err := c.RemoteURL(context.Background(), "/repo")
			require.NoError(t, err)
			assert.Equal(t, tt.wantURL, url)
		})
	}
}

func TestURI2RelPath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		uri  string
		want string
	}{
		{
			name: "https with .git",
			uri:  "https://github.com/berquerant/git-iter-go.git",
			want: "github.com/berquerant/git-iter-go",
		},
		{
			name: "https without .git",
			uri:  "https://github.com/berquerant/git-iter-go",
			want: "github.com/berquerant/git-iter-go",
		},
		{
			name: "https with trailing slash",
			uri:  "https://github.com/berquerant/git-iter-go/",
			want: "github.com/berquerant/git-iter-go",
		},
		{
			name: "http URL",
			uri:  "http://example.com/org/repo.git",
			want: "example.com/org/repo",
		},
		{
			name: "scp-like ssh with .git",
			uri:  "git@github.com:berquerant/git-iter-go.git",
			want: "github.com/berquerant/git-iter-go",
		},
		{
			name: "scp-like ssh without .git",
			uri:  "git@github.com:berquerant/git-iter-go",
			want: "github.com/berquerant/git-iter-go",
		},
		{
			name: "scp-like ssh with nested groups",
			uri:  "git@gitlab.com:group/sub/repo.git",
			want: "gitlab.com/group/sub/repo",
		},
		{
			name: "git:// protocol",
			uri:  "git://github.com/berquerant/git-iter-go.git",
			want: "github.com/berquerant/git-iter-go",
		},
		{
			name: "ssh:// protocol with user and port",
			uri:  "ssh://git@github.com:22/berquerant/git-iter-go.git",
			want: "github.com/berquerant/git-iter-go",
		},
		{
			name: "repo name containing .git in middle",
			uri:  "https://github.com/berquerant/my.git.repo.git",
			want: "github.com/berquerant/my.git.repo",
		},
		{
			name: "scheme-less host/user/repo",
			uri:  "github.com/berquerant/git-iter-go",
			want: "github.com/berquerant/git-iter-go",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := git.URI2RelPath(tt.uri)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestURI2RelPath_Error(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		uri  string
	}{
		{
			name: "empty string",
			uri:  "",
		},
		{
			name: "host only",
			uri:  "https://github.com",
		},
		{
			name: "single word",
			uri:  "notauri",
		},
		{
			name: "path traversal",
			uri:  "https://github.com/berquerant/..",
		},
		{
			name: "leading dash option injection",
			uri:  "--upload-pack=evil/repo",
		},
		{
			name: "leading dash short flag",
			uri:  "-o/repo",
		},
		{
			name: "leading dash hostname in https URL",
			uri:  "https://-evil.com/org/repo.git",
		},
		{
			name: "leading dash hostname in scp syntax",
			uri:  "git@-evil.com:org/repo.git",
		},
		{
			name: "backslash path traversal",
			uri:  `https://github.com/org/..\..\evil.git`,
		},
		{
			name: "percent-encoded backslash traversal",
			uri:  "https://github.com/org/..%5c..%5cevil.git",
		},
		{
			name: "nul byte in URI",
			uri:  "https://github.com/org/repo\x00.git",
		},
		{
			name: "disallowed file scheme",
			uri:  "file://localhost/etc/passwd",
		},
		{
			name: "disallowed ftp scheme",
			uri:  "ftp://example.com/org/repo.git",
		},
		{
			name: "disallowed ext remote helper",
			uri:  "ext::sh -c id% /repo",
		},
		{
			name: "disallowed fd remote helper",
			uri:  "fd::17/repo",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := git.URI2RelPath(tt.uri)
			require.Error(t, err)
		})
	}
}

func TestCommand_Clone(t *testing.T) {
	t.Parallel()

	fake := newFakeRunner()
	c := git.New("git", fake)
	err := c.Clone(context.Background(), "https://github.com/org/repo.git", "/repos/github.com/org/repo", io.Discard)
	require.NoError(t, err)
	assert.Equal(t, [][]string{{"git", "clone", "--", "https://github.com/org/repo.git", "/repos/github.com/org/repo"}}, fake.Calls())
}

func TestResolveCloneDir(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		reposRoot string
		uri       string
		want      string
		wantErr   bool
	}{
		{
			name:      "valid root and URI",
			reposRoot: "/repos",
			uri:       "https://github.com/org/repo.git",
			want:      "/repos/github.com/org/repo",
		},
		{
			name:      "empty reposRoot",
			reposRoot: "",
			uri:       "https://github.com/org/repo.git",
			wantErr:   true,
		},
		{
			name:      "invalid URI",
			reposRoot: "/repos",
			uri:       "invalid",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := git.ResolveCloneDir(tt.reposRoot, tt.uri)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestCommand_EnsureCloned(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		setup     func(t *testing.T, root string, fake *fakeRunner)
		reposRoot func(root string) string
		uri       string
		wantCalls func(targetDir string) [][]string
		wantErr   bool
	}{
		{
			name: "skips clone when repository already exists",
			setup: func(t *testing.T, root string, _ *fakeRunner) {
				require.NoError(t, os.MkdirAll(filepath.Join(root, "github.com", "org", "repo", ".git"), 0o755))
			},
			reposRoot: func(root string) string { return root },
			uri:       "https://github.com/org/repo.git",
			wantCalls: func(_ string) [][]string { return nil },
		},
		{
			name:  "clones repository when not present",
			setup: func(_ *testing.T, _ string, _ *fakeRunner) {},
			reposRoot: func(root string) string {
				return root
			},
			uri: "https://github.com/org/repo.git",
			wantCalls: func(targetDir string) [][]string {
				return [][]string{{"git", "clone", "--", "https://github.com/org/repo.git", targetDir}}
			},
		},
		{
			name: "returns error when clone fails",
			setup: func(_ *testing.T, _ string, fake *fakeRunner) {
				fake.on("clone", func(_ []string, _, _ io.Writer) error {
					return fmt.Errorf("clone failed")
				})
			},
			reposRoot: func(root string) string { return root },
			uri:       "https://github.com/org/repo.git",
			wantErr:   true,
		},
		{
			name:      "returns error when reposRoot is empty",
			setup:     func(_ *testing.T, _ string, _ *fakeRunner) {},
			reposRoot: func(_ string) string { return "" },
			uri:       "https://github.com/org/repo.git",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			fake := newFakeRunner()
			tt.setup(t, root, fake)

			c := git.New("git", fake)
			got, err := c.EnsureCloned(context.Background(), tt.reposRoot(root), tt.uri, io.Discard)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			expectedDir := filepath.Join(root, "github.com", "org", "repo")
			assert.Equal(t, expectedDir, got)
			assert.Equal(t, tt.wantCalls(expectedDir), fake.Calls())
		})
	}
}



