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

// flagPolicy defines an explicit allowlist of safe git flags for a read-only MCP tool.
// Using an exact-match allowlist instead of a blocklist prevents bypassing checks via
// Git's parse_options unambiguous long-option prefix matching (e.g. "--no-ind" -> "--no-index").
type flagPolicy struct {
	// allowedLong lists canonical "--flag" names allowed (exact match before any "=").
	allowedLong set.Set[string]
	// longWithSeparateArg is a subset of allowedLong that unconditionally consumes the next
	// argv token as its value when no "=" is attached (used for flags whose value may start with "-").
	longWithSeparateArg set.Set[string]
	// allowedShort lists allowed single-letter short flags.
	allowedShort set.Set[rune]
	// shortWithAttachedArg is a subset of allowedShort that may consume the remainder of the
	// same token as its argument (e.g. "-U5", "-M50%", "-A3", "-uno"), without skipping the next token.
	shortWithAttachedArg set.Set[rune]
	// shortWithSeparateArg is a subset of allowedShort that unconditionally consumes either
	// the remainder of the same token or the next argv token (e.g. "-e", "-x", "-S").
	shortWithSeparateArg set.Set[rune]
	// allowNumShort allows "-<digits>" context shorthands (e.g. "git grep -3").
	allowNumShort bool
}

var (
	grepFlagPolicy = flagPolicy{
		allowedLong: set.New(
			"--cached",
			"--no-cached",
			"--untracked",
			"--no-untracked",
			"--exclude-standard",
			"--no-exclude-standard",
			"--recurse-submodules",
			"--no-recurse-submodules",
			"--invert-match",
			"--no-invert-match",
			"--ignore-case",
			"--no-ignore-case",
			"--word-regexp",
			"--no-word-regexp",
			"--text",
			"--no-text",
			"--no-textconv",
			"--recursive",
			"--no-recursive",
			"--max-depth",
			"--extended-regexp",
			"--no-extended-regexp",
			"--basic-regexp",
			"--no-basic-regexp",
			"--fixed-strings",
			"--no-fixed-strings",
			"--perl-regexp",
			"--no-perl-regexp",
			"--line-number",
			"--no-line-number",
			"--column",
			"--no-column",
			"--full-name",
			"--no-full-name",
			"--files-with-matches",
			"--no-files-with-matches",
			"--name-only",
			"--no-name-only",
			"--files-without-match",
			"--no-files-without-match",
			"--null",
			"--no-null",
			"--only-matching",
			"--no-only-matching",
			"--count",
			"--no-count",
			"--color",
			"--no-color",
			"--break",
			"--no-break",
			"--heading",
			"--no-heading",
			"--context",
			"--no-context",
			"--before-context",
			"--after-context",
			"--threads",
			"--no-threads",
			"--show-function",
			"--no-show-function",
			"--function-context",
			"--no-function-context",
			"--and",
			"--or",
			"--not",
			"--quiet",
			"--no-quiet",
			"--all-match",
			"--no-all-match",
			"--max-count",
			"--no-max-count",
		),
		allowedShort:         set.New('v', 'i', 'w', 'a', 'I', 'r', 'E', 'G', 'F', 'P', 'n', 'h', 'H', 'l', 'L', 'z', 'o', 'c', 'C', 'B', 'A', 'p', 'W', 'e', 'q', 'm'),
		shortWithAttachedArg: set.New('m', 'A', 'B', 'C'),
		shortWithSeparateArg: set.New('e'),
		allowNumShort:        true,
	}

	diffFlagPolicy = flagPolicy{
		allowedLong: set.New(
			"--patch",
			"--no-patch",
			"--unified",
			"--function-context",
			"--no-function-context",
			"--raw",
			"--patch-with-raw",
			"--patch-with-stat",
			"--numstat",
			"--shortstat",
			"--dirstat",
			"--cumulative",
			"--dirstat-by-file",
			"--check",
			"--summary",
			"--name-only",
			"--name-status",
			"--stat",
			"--stat-width",
			"--stat-name-width",
			"--stat-graph-width",
			"--stat-count",
			"--compact-summary",
			"--no-compact-summary",
			"--binary",
			"--full-index",
			"--no-full-index",
			"--color",
			"--no-color",
			"--ws-error-highlight",
			"--abbrev",
			"--no-abbrev",
			"--src-prefix",
			"--dst-prefix",
			"--line-prefix",
			"--no-prefix",
			"--default-prefix",
			"--inter-hunk-context",
			"--output-indicator-new",
			"--output-indicator-old",
			"--output-indicator-context",
			"--break-rewrites",
			"--find-renames",
			"--irreversible-delete",
			"--find-copies",
			"--find-copies-harder",
			"--no-find-copies-harder",
			"--no-renames",
			"--rename-empty",
			"--no-rename-empty",
			"--follow",
			"--no-follow",
			"--minimal",
			"--ignore-all-space",
			"--ignore-space-change",
			"--ignore-space-at-eol",
			"--ignore-cr-at-eol",
			"--ignore-blank-lines",
			"--ignore-matching-lines",
			"--no-ignore-matching-lines",
			"--indent-heuristic",
			"--no-indent-heuristic",
			"--patience",
			"--histogram",
			"--diff-algorithm",
			"--anchored",
			"--word-diff",
			"--word-diff-regex",
			"--color-words",
			"--color-moved",
			"--no-color-moved",
			"--color-moved-ws",
			"--relative",
			"--no-relative",
			"--text",
			"--no-text",
			"--exit-code",
			"--no-exit-code",
			"--quiet",
			"--no-quiet",
			"--no-ext-diff",
			"--no-textconv",
			"--ignore-submodules",
			"--submodule",
			"--ita-invisible-in-index",
			"--ita-visible-in-index",
			"--pickaxe-all",
			"--pickaxe-regex",
			"--rotate-to",
			"--skip-to",
			"--find-object",
			"--diff-filter",
			"--max-depth",
			"--cached",
			"--staged",
			"--merge-base",
		),
		longWithSeparateArg: set.New(
			"--src-prefix",
			"--dst-prefix",
			"--line-prefix",
			"--output-indicator-new",
			"--output-indicator-old",
			"--output-indicator-context",
			"--ignore-matching-lines",
			"--anchored",
			"--word-diff-regex",
		),
		allowedShort:         set.New('p', 's', 'u', 'U', 'W', 'X', 'z', 'B', 'M', 'D', 'C', 'l', 'w', 'b', 'I', 'a', 'R', 'S', 'G'),
		shortWithAttachedArg: set.New('U', 'X', 'B', 'M', 'C', 'l'),
		shortWithSeparateArg: set.New('S', 'G', 'I'),
	}

	lsFilesFlagPolicy = flagPolicy{
		allowedLong: set.New(
			"--cached",
			"--deleted",
			"--modified",
			"--others",
			"--ignored",
			"--stage",
			"--directory",
			"--no-empty-directory",
			"--unmerged",
			"--killed",
			"--resolve-undo",
			"--exclude",
			"--exclude-standard",
			"--error-unmatch",
			"--full-name",
			"--recurse-submodules",
			"--abbrev",
			"--debug",
			"--eol",
			"--deduplicate",
			"--sparse",
			"--format",
		),
		longWithSeparateArg:  set.New("--exclude", "--format"),
		allowedShort:         set.New('c', 'd', 'm', 'o', 'i', 's', 'u', 'k', 'z', 't', 'v', 'f', 'x'),
		shortWithSeparateArg: set.New('x'),
	}

	statusFlagPolicy = flagPolicy{
		allowedLong: set.New(
			"--short",
			"--branch",
			"--show-stash",
			"--porcelain",
			"--long",
			"--verbose",
			"--untracked-files",
			"--ignore-submodules",
			"--ignored",
			"--null",
			"--column",
			"--no-column",
			"--ahead-behind",
			"--no-ahead-behind",
			"--renames",
			"--no-renames",
			"--find-renames",
			"--no-lock-index",
		),
		allowedShort:         set.New('s', 'b', 'v', 'u', 'z', 'M'),
		shortWithAttachedArg: set.New('u', 'M'),
	}
)

func validateGrepArgs(args []string) error {
	return validateGitFlags("git_iter_grep", args, grepFlagPolicy)
}

func validateDiffFlags(flags []string) error {
	return validateGitFlags("git_iter_diff", flags, diffFlagPolicy)
}

func validateLsFilesFlags(flags []string) error {
	return validateGitFlags("git_iter_ls_files", flags, lsFilesFlagPolicy)
}

func validateStatusFlags(flags []string) error {
	return validateGitFlags("git_iter_status", flags, statusFlagPolicy)
}

// validateGitFlags enforces policy against flags passed to read-only MCP git tools.
// Scanning stops at "--" because subsequent arguments are positional/pathspec values.
func validateGitFlags(toolName string, args []string, policy flagPolicy) error {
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
			name, _, hasEq := strings.Cut(arg, "=")
			if !policy.allowedLong.Has(name) {
				return fmt.Errorf("%s: flag %q is not allowed", toolName, name)
			}
			if !hasEq && policy.longWithSeparateArg.Has(name) {
				skipNext = true
			}
			continue
		}
		if len(arg) > 1 && arg[0] == '-' {
			nextSkip, err := validateShortFlagToken(toolName, arg[1:], policy)
			if err != nil {
				return err
			}
			skipNext = nextSkip
		}
	}
	return nil
}

func validateShortFlagToken(toolName, token string, policy flagPolicy) (bool, error) {
	if policy.allowNumShort && isAllASCIIZeroToNine(token) {
		return false, nil
	}
	runes := []rune(token)
	for i, r := range runes {
		if !policy.allowedShort.Has(r) {
			return false, fmt.Errorf("%s: flag \"-%c\" is not allowed", toolName, r)
		}
		if policy.shortWithSeparateArg.Has(r) {
			// The remainder of this token (or the next token if r is last) is the flag's argument.
			return i == len(runes)-1, nil
		}
		if policy.shortWithAttachedArg.Has(r) {
			// Any remaining characters in this token are the flag's attached argument.
			return false, nil
		}
	}
	return false, nil
}

func isAllASCIIZeroToNine(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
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
