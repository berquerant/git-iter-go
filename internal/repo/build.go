package repo

import (
	"errors"
	"fmt"
	"regexp"

	"github.com/berquerant/git-iter-go/internal/git"
)

// ErrConflictingFilterFlags is returned when both dirty-only and clean-only are set.
var ErrConflictingFilterFlags = errors.New("cannot specify both dirty-only and clean-only")

// ErrConflictingBranchFlags is returned when both default-branch-only and not-default-branch-only are set.
var ErrConflictingBranchFlags = errors.New("cannot specify both default-branch-only and not-default-branch-only")

// FinderOptions configures the repository discovery, filtering, sorting, and limiting pipeline.
type FinderOptions struct {
	Base                 Finder
	ReposRoot            string
	ListRepos            string
	Patterns             []string
	Sort                 bool
	SortReverse          bool
	Limit                int
	DirtyOnly            bool
	CleanOnly            bool
	DefaultBranchOnly    bool
	NotDefaultBranchOnly bool
	Branch               string
	RemoteURL            string
	GitCommand           string
}

// BuildFinder constructs a Finder pipeline from opts.
// Filters are applied before Limit so that Limit caps the final matching repositories.
func BuildFinder(opts FinderOptions) (Finder, error) {
	if opts.DirtyOnly && opts.CleanOnly {
		return nil, ErrConflictingFilterFlags
	}
	if opts.DefaultBranchOnly && opts.NotDefaultBranchOnly {
		return nil, ErrConflictingBranchFlags
	}

	base := opts.Base
	if base == nil {
		base = NewFinder(opts.ReposRoot, opts.ListRepos)
	}

	finder, err := NewFilteredFinder(base, opts.Patterns)
	if err != nil {
		return nil, fmt.Errorf("invalid pattern: %w", err)
	}
	finder = NewSortedFinder(finder, opts.Sort, opts.SortReverse)

	var g *git.Command
	getGit := func() *git.Command {
		if g == nil {
			gitCmd := opts.GitCommand
			if gitCmd == "" {
				gitCmd = "git"
			}
			g = git.New(gitCmd, nil)
		}
		return g
	}

	if opts.DirtyOnly || opts.CleanOnly {
		finder = NewStatusFilterFinder(finder, getGit(), opts.DirtyOnly, opts.CleanOnly)
	}
	if opts.DefaultBranchOnly || opts.NotDefaultBranchOnly {
		finder = NewDefaultBranchFilterFinder(finder, getGit(), opts.DefaultBranchOnly, opts.NotDefaultBranchOnly)
	}
	if opts.Branch != "" {
		re, err := regexp.Compile(opts.Branch)
		if err != nil {
			return nil, fmt.Errorf("invalid branch regex %q: %w", opts.Branch, err)
		}
		finder = NewBranchFilterFinder(finder, getGit(), re)
	}
	if opts.RemoteURL != "" {
		re, err := regexp.Compile(opts.RemoteURL)
		if err != nil {
			return nil, fmt.Errorf("invalid remote-url regex %q: %w", opts.RemoteURL, err)
		}
		finder = NewRemoteURLFilterFinder(finder, getGit(), re)
	}

	finder = NewLimitedFinder(finder, opts.Limit)
	return finder, nil
}
