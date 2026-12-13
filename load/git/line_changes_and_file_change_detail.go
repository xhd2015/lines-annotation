package git

import (
	"github.com/xhd2015/go-coverage/git"
	"github.com/xhd2015/go-coverage/line"

	"github.com/xhd2015/lines-annotation/model"
	"github.com/xhd2015/lines-annotation/model/filter"
	path_filter "github.com/xhd2015/lines-annotation/path/filter"
)

type LoadLineChangesOptions = filter.Options

// GitPathPatterns builds git pathspec from LoadLineChanges options so vendor /
// node_modules / files outside the language's suffixes are excluded in ls-files
// and diff, not only after the fact in Go.
func GitPathPatterns(opts *LoadLineChangesOptions) []string {
	patterns := gitSuffixPatterns(opts)
	opts = filter.WithDefaultPathSegments(opts)
	for _, seg := range opts.ExcludePathSegments {
		if seg == "" {
			continue
		}
		patterns = append(patterns, ":(exclude)"+seg, ":(exclude)"+seg+"/**")
	}
	return patterns
}

// gitSuffixPatterns turns Options.Suffix / ExcludeSuffix into git pathspec.
// An empty suffix set still means Go, matching MakeFilter("") / IsGo().
func gitSuffixPatterns(opts *LoadLineChangesOptions) []string {
	suffixes := []string{".go"}
	excludeSuffixes := []string{"_test.go"}
	if opts != nil {
		if len(opts.Suffix) > 0 {
			suffixes = opts.Suffix
		}
		if len(opts.ExcludeSuffix) > 0 || len(opts.Suffix) > 0 {
			excludeSuffixes = opts.ExcludeSuffix
		}
	}
	patterns := make([]string, 0, len(suffixes)+len(excludeSuffixes))
	for _, suffix := range suffixes {
		if suffix == "" {
			continue
		}
		patterns = append(patterns, "*"+suffix)
	}
	for _, suffix := range excludeSuffixes {
		if suffix == "" {
			continue
		}
		patterns = append(patterns, ":(exclude)*"+suffix)
	}
	return patterns
}

// matchLoadSuffix applies Options.MatchSuffix, but an empty suffix set still
// means Go — the same default GitPathPatterns uses. Options.MatchSuffix itself
// treats an empty set as "any file".
func matchLoadSuffix(opts *LoadLineChangesOptions, file string) bool {
	if opts == nil || (len(opts.Suffix) == 0 && len(opts.ExcludeSuffix) == 0) {
		goOpts := filter.Options{Suffix: []string{".go"}, ExcludeSuffix: []string{"_test.go"}}
		return goOpts.MatchSuffix(file)
	}
	return opts.MatchSuffix(file)
}

func LoadLineChangesWithFilter(gitDir string, commitHash string, compareCommitHash string, check func(file string) bool) (*model.ProjectAnnotation, error) {
	return LoadLineChangesWithFilterOpts(gitDir, commitHash, compareCommitHash, nil, check)
}

// LoadLineChangesWithFilterOpts is the language-aware form of
// LoadLineChangesWithFilter: pathspec comes from opts (MakeFilter(lang) for a
// Java report), and check still applies after git has listed the files.
// A nil opts keeps the historical Go pathspec, matching LoadLineChangesWithFilter.
func LoadLineChangesWithFilterOpts(gitDir string, commitHash string, compareCommitHash string, opts *LoadLineChangesOptions, check func(file string) bool) (*model.ProjectAnnotation, error) {
	segments := filter.DefaultExcludePathSegments()
	if opts != nil && len(opts.ExcludePathSegments) > 0 {
		segments = opts.ExcludePathSegments
	}
	return loadLineChangesWithFilter(gitDir, commitHash, compareCommitHash, GitPathPatterns(opts), func(file string) bool {
		if filter.HasExcludedPathSegment(file, segments) {
			return false
		}
		return check == nil || check(file)
	})
}

func loadLineChangesWithFilter(gitDir string, commitHash string, compareCommitHash string, pathPatterns []string, filter func(file string) bool) (*model.ProjectAnnotation, error) {
	gitDiff := git.NewGitDiffWithPatterns(gitDir, compareCommitHash, commitHash, pathPatterns)

	// map the content
	changedFilesRanger, err := line.MakeGitDiffRanger(gitDiff, func(file string) bool {
		_, ok, err := gitDiff.GetOldFile(file)
		if err != nil {
			panic(err)
		}
		if !ok {
			// if it does not have a corresponding old file,
			// then don't modify anything
			return false
		}
		if filter != nil && !filter(file) {
			return false
		}
		return true
	})
	if err != nil {
		return nil, err
	}

	changes, err := line.CollectChanges(changedFilesRanger)
	if err != nil {
		return nil, err
	}

	// for all files:
	//   if the file is new, do nothing
	//   if there is a diff, iterate each change to collect line changes
	allFiles, err := gitDiff.AllFilesDetailsV2()
	if err != nil {
		return nil, err
	}

	files := make(model.FileAnnotationMapping)
	for file, fd := range allFiles {
		if filter != nil && !filter(file) {
			continue
		}
		fileAnn := &model.FileAnnotation{
			ChangeDetail: fd,
		}

		if !fd.IsNew {
			if fd.ContentChanged {
				fileAnn.LineChanges = changes[file]
			}
		}
		files[model.RelativeFile(file)] = fileAnn
	}

	return &model.ProjectAnnotation{
		Files: files,
		Types: map[model.AnnotationType]bool{
			model.AnnotationType_LineChanges:  true,
			model.AnnotationType_ChangeDetail: true,
		},
	}, nil
}

// for
func LoadLineChanges(gitDir string, commitHash string, compareCommitHash string, opts *LoadLineChangesOptions) (*model.ProjectAnnotation, error) {
	opts = filter.WithDefaultPathSegments(opts)
	var fileFilter *path_filter.FileFilter
	if opts != nil && (len(opts.Include) > 0 || len(opts.Exclude) > 0) {
		fileFilter = path_filter.NewFileFilter(opts.Include, opts.Exclude)
	}
	return loadLineChangesWithFilter(gitDir, commitHash, compareCommitHash, GitPathPatterns(opts), func(file string) bool {
		if !matchLoadSuffix(opts, file) {
			return false
		}
		if fileFilter != nil && !fileFilter.MatchFile(file) {
			return false
		}
		if opts != nil && filter.HasExcludedPathSegment(file, opts.ExcludePathSegments) {
			return false
		}
		return true
	})
}
