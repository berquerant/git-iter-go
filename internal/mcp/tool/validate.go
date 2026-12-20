package tool

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/berquerant/git-iter-go/internal/config"
	"github.com/berquerant/git-iter-go/internal/set"
)

var (
	grepForbiddenLong = set.New(
		"--open-files-in-pager",
		"--no-index",
		"--file",
		"--textconv",
		"--ext-diff",
	)
	grepForbiddenShort = set.New('O', 'f')
	grepShortWithArg   = set.New('e', 'm', 'A', 'B', 'C')

	diffForbiddenLong = set.New(
		"--output",
		"--no-index",
		"--ext-diff",
		"--textconv",
	)

	lsFilesForbiddenLong  = set.New("--exclude-from", "--no-index")
	lsFilesForbiddenShort = set.New('X')
	lsFilesShortWithArg   = set.New('x')

	statusForbiddenLong = set.New(
		"--no-index",
		"--output",
		"--ext-diff",
		"--textconv",
	)
)

func validateGrepArgs(args []string) error {
	return validateGitFlags("git_iter_grep", args, grepForbiddenLong, grepForbiddenShort, grepShortWithArg)
}

func validateDiffFlags(flags []string) error {
	return validateGitFlags("git_iter_diff", flags, diffForbiddenLong, nil, nil)
}

func validateLsFilesFlags(flags []string) error {
	return validateGitFlags("git_iter_ls_files", flags, lsFilesForbiddenLong, lsFilesForbiddenShort, lsFilesShortWithArg)
}

func validateStatusFlags(flags []string) error {
	return validateGitFlags("git_iter_status", flags, statusForbiddenLong, nil, nil)
}

// validateGitFlags rejects disallowed flags passed to read-only MCP git tools.
// Scanning stops at "--" because subsequent arguments are positional/pathspec values.
func validateGitFlags(
	toolName string,
	args []string,
	forbiddenLong set.Set[string],
	forbiddenShort set.Set[rune],
	shortWithArg set.Set[rune],
) error {
	skipNext := false
	for _, arg := range args {
		if skipNext {
			skipNext = false
			continue
		}
		if arg == "--" {
			break
		}
		if strings.HasPrefix(arg, "--") {
			name, _, _ := strings.Cut(arg, "=")
			if forbiddenLong.Has(name) {
				return fmt.Errorf("%s: flag %q is not allowed", toolName, name)
			}
			continue
		}
		if len(arg) > 1 && arg[0] == '-' {
			runes := []rune(arg[1:])
			for i, r := range runes {
				if forbiddenShort.Has(r) {
					return fmt.Errorf("%s: flag \"-%c\" is not allowed", toolName, r)
				}
				if shortWithArg.Has(r) {
					// The remainder of this token (or the next token if r is last) is the flag's argument.
					if i == len(runes)-1 {
						skipNext = true
					}
					break
				}
			}
		}
	}
	return nil
}

// resolveReposRoot resolves the effective repos_root and list_repos while enforcing
// server-configured root containment. When cfg.ReposRoot is set, caller-supplied
// requestedRoot must remain within cfg.ReposRoot. When only cfg.ListRepos is set,
// caller-supplied requestedRoot overrides are rejected.
func resolveReposRoot(cfg *config.Config, requestedRoot string) (string, string, error) {
	if cfg == nil || (cfg.ReposRoot == "" && cfg.ListRepos == "") {
		if requestedRoot == "" {
			return "", "", fmt.Errorf("repos_root must be specified in parameters or via server configuration")
		}
		return requestedRoot, "", nil
	}

	if requestedRoot == "" {
		return cfg.ReposRoot, cfg.ListRepos, nil
	}

	if cfg.ReposRoot == "" {
		return "", "", fmt.Errorf("repos_root override is not allowed when server is configured with list-repos")
	}

	within, err := isPathWithinRoot(cfg.ReposRoot, requestedRoot)
	if err != nil {
		return "", "", fmt.Errorf("validate repos_root %q: %w", requestedRoot, err)
	}
	if !within {
		return "", "", fmt.Errorf("repos_root %q is outside configured root %q", requestedRoot, cfg.ReposRoot)
	}
	return requestedRoot, "", nil
}

func isPathWithinRoot(allowedRoot, requested string) (bool, error) {
	base, err := resolveCanonicalPath(allowedRoot)
	if err != nil {
		return false, err
	}
	target, err := resolveCanonicalPath(requested)
	if err != nil {
		return false, err
	}
	rel, err := filepath.Rel(base, target)
	if err != nil {
		return false, err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return false, nil
	}
	return true, nil
}

// resolveCanonicalPath returns an absolute, symlink-resolved path.
// If p does not exist yet, it resolves symlinks on the deepest existing ancestor
// and appends the remaining relative path segments.
func resolveCanonicalPath(p string) (string, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return resolved, nil
	} else if fi, lerr := os.Lstat(abs); lerr == nil && fi.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("cannot resolve symlink %q: %w", p, err)
	}

	var tail []string
	cur := abs
	for {
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		tail = append(tail, filepath.Base(cur))
		cur = parent
		if _, err := os.Lstat(cur); err == nil {
			resolved, err := filepath.EvalSymlinks(cur)
			if err != nil {
				return "", err
			}
			for _, t := range slices.Backward(tail) {
				resolved = filepath.Join(resolved, t)
			}
			return filepath.Clean(resolved), nil
		}
	}
	return filepath.Clean(abs), nil
}
