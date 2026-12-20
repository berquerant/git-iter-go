package repo_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/berquerant/git-iter-go/internal/repo"
	"github.com/berquerant/git-iter-go/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func initRealGitRepo(t *testing.T, root, name string) string {
	t.Helper()
	dir := filepath.Join(root, name)
	require.NoError(t, os.MkdirAll(dir, 0o755))
	cmd := exec.Command("git", "init", dir)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "git init failed: %s", string(out))
	return dir
}

func TestBuildFinder_LimitAppliedAfterGitFilters(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	// a-clean sorts first and is clean; b-dirty and c-dirty are dirty.
	_ = initRealGitRepo(t, root, "a-clean")
	dirty1 := initRealGitRepo(t, root, "b-dirty")
	dirty2 := initRealGitRepo(t, root, "c-dirty")
	require.NoError(t, os.WriteFile(filepath.Join(dirty1, "untracked.txt"), []byte("dirty\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dirty2, "untracked.txt"), []byte("dirty\n"), 0o644))

	finder, err := repo.BuildFinder(repo.FinderOptions{
		ReposRoot: root,
		Sort:      true,
		DirtyOnly: true,
		Limit:     1,
	})
	require.NoError(t, err)

	got, err := finder.Find(context.Background())
	require.NoError(t, err)
	assert.Equal(t, []string{dirty1}, got)
}

func TestBuildFinder_ValidationErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		opts    repo.FinderOptions
		wantErr error
	}{
		{
			name:    "conflicting status filters",
			opts:    repo.FinderOptions{DirtyOnly: true, CleanOnly: true},
			wantErr: repo.ErrConflictingFilterFlags,
		},
		{
			name:    "conflicting branch filters",
			opts:    repo.FinderOptions{DefaultBranchOnly: true, NotDefaultBranchOnly: true},
			wantErr: repo.ErrConflictingBranchFlags,
		},
		{
			name: "invalid pattern regex",
			opts: repo.FinderOptions{Patterns: []string{"[unclosed"}},
		},
		{
			name: "invalid branch regex",
			opts: repo.FinderOptions{Branch: "[unclosed"},
		},
		{
			name: "invalid remote-url regex",
			opts: repo.FinderOptions{RemoteURL: "[unclosed"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := repo.BuildFinder(tc.opts)
			require.Error(t, err)
			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
			}
		})
	}
}

func TestFilesystemFinder_SymlinkRoot(t *testing.T) {
	t.Parallel()

	realRoot := t.TempDir()
	_ = testutil.MakeGitRepo(t, realRoot, "repo1")

	linkParent := t.TempDir()
	linkRoot := filepath.Join(linkParent, "repos-link")
	require.NoError(t, os.Symlink(realRoot, linkRoot))

	finder := &repo.FilesystemFinder{Root: linkRoot}
	got, err := finder.Find(context.Background())
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "repo1", filepath.Base(got[0]))
}
