package tool

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/berquerant/git-iter-go/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateGrepArgs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{name: "simple pattern", args: []string{"hello"}, wantErr: false},
		{name: "safe flags", args: []string{"-n", "-i", "--heading", "foo"}, wantErr: false},
		{name: "numeric context shorthand", args: []string{"-3", "-A2", "-B", "2", "--max-count=5", "foo"}, wantErr: false},
		{name: "dash-e with O in pattern", args: []string{"-eO", "bar"}, wantErr: false},
		{name: "dash-e separate arg with -O", args: []string{"-e", "-O", "bar"}, wantErr: false},
		{name: "forbidden after double dash is positional", args: []string{"--", "-O", "--no-index"}, wantErr: false},
		{name: "reject -O", args: []string{"-O", "sh", "foo"}, wantErr: true},
		{name: "reject attached -O", args: []string{"-Osh", "foo"}, wantErr: true},
		{name: "reject bundled -nO", args: []string{"-nOsh", "foo"}, wantErr: true},
		{name: "reject --open-files-in-pager", args: []string{"--open-files-in-pager=sh", "foo"}, wantErr: true},
		{name: "reject abbreviated --open-files", args: []string{"--open-files=sh", "foo"}, wantErr: true},
		{name: "reject --no-index", args: []string{"--no-index", "foo", "/etc/passwd"}, wantErr: true},
		{name: "reject abbreviated --no-ind", args: []string{"--no-ind", "foo", "/etc/passwd"}, wantErr: true},
		{name: "reject -f", args: []string{"-f", "/etc/passwd"}, wantErr: true},
		{name: "reject --file", args: []string{"--file=/etc/passwd"}, wantErr: true},
		{name: "reject --textconv", args: []string{"--textconv", "foo"}, wantErr: true},
		{name: "reject abbreviated --textc", args: []string{"--textc", "foo"}, wantErr: true},
		{name: "reject --ext-diff", args: []string{"--ext-diff", "foo"}, wantErr: true},
		{name: "reject abbreviated --ext-d", args: []string{"--ext-d", "foo"}, wantErr: true},
		{name: "reject smuggling after attached-only short flag -A", args: []string{"-A", "--no-index", "foo"}, wantErr: true},
		{name: "reject unknown long flag by default", args: []string{"--unknown-flag", "foo"}, wantErr: true},
		{name: "reject unknown short flag by default", args: []string{"-Z", "foo"}, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := validateGrepArgs(tc.args)
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateDiffFlags(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		flags   []string
		wantErr bool
	}{
		{name: "safe flags", flags: []string{"--stat", "--cached", "HEAD~1"}, wantErr: false},
		{name: "safe short and value flags", flags: []string{"-U5", "-M50%", "--diff-filter=AM", "--output-indicator-old", "-", "-S", "-foo"}, wantErr: false},
		{name: "output-indicator allowed", flags: []string{"--output-indicator-new=+"}, wantErr: false},
		{name: "after double dash allowed", flags: []string{"--", "--output=/tmp/x", "-O/etc/passwd"}, wantErr: false},
		{name: "reject --output=", flags: []string{"--output=/tmp/evil"}, wantErr: true},
		{name: "reject --output separate", flags: []string{"--output", "/tmp/evil"}, wantErr: true},
		{name: "reject abbreviated --outp", flags: []string{"--outp=/tmp/evil"}, wantErr: true},
		{name: "reject -O orderfile attached", flags: []string{"-O/etc/passwd"}, wantErr: true},
		{name: "reject -O orderfile separate", flags: []string{"-O", "/etc/passwd"}, wantErr: true},
		{name: "reject bundled -pO", flags: []string{"-pO/etc/passwd"}, wantErr: true},
		{name: "reject --no-index", flags: []string{"--no-index", "/a", "/b"}, wantErr: true},
		{name: "reject abbreviated --no-ind", flags: []string{"--no-ind", "/a", "/b"}, wantErr: true},
		{name: "reject --ext-diff", flags: []string{"--ext-diff"}, wantErr: true},
		{name: "reject --textconv", flags: []string{"--textconv"}, wantErr: true},
		{name: "reject smuggling after attached-only short flag -M", flags: []string{"-M", "--no-index"}, wantErr: true},
		{name: "reject unknown flag by default", flags: []string{"--unknown-diff-flag"}, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := validateDiffFlags(tc.flags)
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateLsFilesFlags(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		flags   []string
		wantErr bool
	}{
		{name: "safe flags", flags: []string{"-o", "--exclude-standard"}, wantErr: false},
		{name: "safe exclude and format separate arg", flags: []string{"--exclude", "-foo", "--format", "%(path)"}, wantErr: false},
		{name: "dash-x with X pattern", flags: []string{"-xX", "-o"}, wantErr: false},
		{name: "dash-x separate arg -X", flags: []string{"-x", "-X"}, wantErr: false},
		{name: "reject -X", flags: []string{"-X", "/etc/passwd"}, wantErr: true},
		{name: "reject --exclude-from", flags: []string{"--exclude-from=/etc/passwd"}, wantErr: true},
		{name: "reject abbreviated --exclude-fr", flags: []string{"--exclude-fr=/etc/passwd"}, wantErr: true},
		{name: "reject --exclude-per-directory", flags: []string{"--exclude-per-directory=.gitignore"}, wantErr: true},
		{name: "reject --no-index", flags: []string{"--no-index"}, wantErr: true},
		{name: "reject unknown flag by default", flags: []string{"--unknown-ls-flag"}, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := validateLsFilesFlags(tc.flags)
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateStatusFlags(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		flags   []string
		wantErr bool
	}{
		{name: "safe flags", flags: []string{"--short", "--branch", "-uno", "--porcelain=v2", "--null"}, wantErr: false},
		{name: "reject --output=", flags: []string{"--output=/tmp/evil"}, wantErr: true},
		{name: "reject --no-index", flags: []string{"--no-index"}, wantErr: true},
		{name: "reject abbreviated --no-ind", flags: []string{"--no-ind"}, wantErr: true},
		{name: "reject smuggling after -u", flags: []string{"-u", "--no-index"}, wantErr: true},
		{name: "reject unknown flag by default", flags: []string{"--unknown-status-flag"}, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := validateStatusFlags(tc.flags)
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestResolveReposRoot(t *testing.T) {
	t.Parallel()

	allowedRoot := t.TempDir()
	subDir := filepath.Join(allowedRoot, "org")
	require.NoError(t, os.MkdirAll(subDir, 0o755))
	outsideDir := t.TempDir()

	symlinkEscape := filepath.Join(allowedRoot, "escape-link")
	require.NoError(t, os.Symlink(outsideDir, symlinkEscape))

	tests := []struct {
		name          string
		cfg           *config.Config
		requestedRoot string
		wantRoot      string
		wantListRepos string
		wantErr       bool
	}{
		{
			name:          "no config and no requested root",
			cfg:           &config.Config{},
			requestedRoot: "",
			wantErr:       true,
		},
		{
			name:          "no config allows requested root",
			cfg:           &config.Config{},
			requestedRoot: outsideDir,
			wantRoot:      outsideDir,
		},
		{
			name:          "uses configured root when requested is empty",
			cfg:           &config.Config{ReposRoot: allowedRoot},
			requestedRoot: "",
			wantRoot:      allowedRoot,
		},
		{
			name:          "allows subdirectory within configured root",
			cfg:           &config.Config{ReposRoot: allowedRoot},
			requestedRoot: subDir,
			wantRoot:      subDir,
		},
		{
			name:          "allows non-existent subdirectory within configured root",
			cfg:           &config.Config{ReposRoot: allowedRoot},
			requestedRoot: filepath.Join(allowedRoot, "new-org", "team"),
			wantRoot:      filepath.Join(allowedRoot, "new-org", "team"),
		},
		{
			name:          "rejects sibling directory outside configured root",
			cfg:           &config.Config{ReposRoot: allowedRoot},
			requestedRoot: outsideDir,
			wantErr:       true,
		},
		{
			name:          "rejects dot-dot escape",
			cfg:           &config.Config{ReposRoot: allowedRoot},
			requestedRoot: filepath.Join(allowedRoot, "..", filepath.Base(outsideDir)),
			wantErr:       true,
		},
		{
			name:          "rejects symlink pointing outside configured root",
			cfg:           &config.Config{ReposRoot: allowedRoot},
			requestedRoot: symlinkEscape,
			wantErr:       true,
		},
		{
			name:          "uses configured list-repos when requested is empty",
			cfg:           &config.Config{ListRepos: "echo /tmp/repo"},
			requestedRoot: "",
			wantListRepos: "echo /tmp/repo",
		},
		{
			name:          "rejects repos_root override when server only configures list-repos",
			cfg:           &config.Config{ListRepos: "echo /tmp/repo"},
			requestedRoot: outsideDir,
			wantErr:       true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			gotRoot, gotList, err := resolveReposRoot(tc.cfg, tc.requestedRoot)
			if tc.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantRoot, gotRoot)
			assert.Equal(t, tc.wantListRepos, gotList)
		})
	}
}
