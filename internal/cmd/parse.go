package cmd

import (
	"github.com/berquerant/git-iter-go/internal/cmd/parse"
	"github.com/berquerant/git-iter-go/internal/config"
	"github.com/berquerant/git-iter-go/internal/repo"
)

// ErrConflictingFilterFlags is returned when both --dirty-only and --clean-only are set.
var ErrConflictingFilterFlags = repo.ErrConflictingFilterFlags

// ErrConflictingBranchFlags is returned when both --default-branch-only and --not-default-branch-only are set.
var ErrConflictingBranchFlags = repo.ErrConflictingBranchFlags

// buildFinder constructs a filtered, sorted, and limited Finder from config and patterns.
func buildFinder(cfg *config.Config, patterns []string) (repo.Finder, error) {
	return repo.BuildFinder(repo.FinderOptions{
		ReposRoot:            cfg.ReposRoot,
		ListRepos:            cfg.ListRepos,
		Patterns:             patterns,
		Sort:                 cfg.Sort,
		SortReverse:          cfg.SortReverse,
		Limit:                cfg.Limit,
		DirtyOnly:            cfg.DirtyOnly,
		CleanOnly:            cfg.CleanOnly,
		DefaultBranchOnly:    cfg.DefaultBranchOnly,
		NotDefaultBranchOnly: cfg.NotDefaultBranchOnly,
		Branch:               cfg.Branch,
		RemoteURL:            cfg.RemoteURL,
		GitCommand:           cfg.GitCommandOrFallback(),
	})
}

// Aliases for types and functions moved to internal/cmd/parse.
type (
	DoArgs      = parse.DoArgs
	GrepArgs    = parse.GrepArgs
	ListArgs    = parse.ListArgs
	ReadArgs    = parse.ReadArgs
	PullArgs    = parse.PullArgs
	FetchArgs   = parse.FetchArgs
	LsFilesArgs = parse.LsFilesArgs
	StatusArgs  = parse.StatusArgs
	DiffArgs    = parse.DiffArgs
	GetArgs     = parse.GetArgs
)

var (
	ParseDoArgs              = parse.ParseDoArgs
	ParseDoArgsWithDash      = parse.ParseDoArgsWithDash
	ParseGrepArgs            = parse.ParseGrepArgs
	ParseGrepArgsWithDash    = parse.ParseGrepArgsWithDash
	ParseListArgs            = parse.ParseListArgs
	ParseReadArgs            = parse.ParseReadArgs
	ParsePullArgs            = parse.ParsePullArgs
	ParsePullArgsWithDash    = parse.ParsePullArgsWithDash
	ParseFetchArgs           = parse.ParseFetchArgs
	ParseFetchArgsWithDash   = parse.ParseFetchArgsWithDash
	ParseLsFilesArgs         = parse.ParseLsFilesArgs
	ParseLsFilesArgsWithDash = parse.ParseLsFilesArgsWithDash
	ParseStatusArgs          = parse.ParseStatusArgs
	ParseStatusArgsWithDash  = parse.ParseStatusArgsWithDash
	ParseDiffArgs            = parse.ParseDiffArgs
	ParseDiffArgsWithDash    = parse.ParseDiffArgsWithDash
	ParseGetArgs             = parse.ParseGetArgs
)
