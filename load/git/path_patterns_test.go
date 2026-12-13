package git

import (
	"testing"

	annfilter "github.com/xhd2015/lines-annotation/filter"
	"github.com/xhd2015/lines-annotation/model/lang"
)

func TestGitPathPatterns(t *testing.T) {
	got := GitPathPatterns(&LoadLineChangesOptions{
		ExcludePathSegments: []string{"vendor", "node_modules", ""},
	})
	want := []string{
		"*.go",
		":(exclude)*_test.go",
		":(exclude)vendor",
		":(exclude)vendor/**",
		":(exclude)node_modules",
		":(exclude)node_modules/**",
	}
	if len(got) != len(want) {
		t.Fatalf("len=%d want %d: %#v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("pat[%d]=%q want %q", i, got[i], want[i])
		}
	}
}

func TestGitPathPatternsFromJavaFilter(t *testing.T) {
	// DiffProfile / DoLoadLineChanges must pass MakeFilter(lang), not a
	// hand-built Options, or the java pathspec never leaves this package.
	got := GitPathPatterns(annfilter.MakeFilter(lang.ProfileLanguage_Java))
	want := []string{
		"*.java",
		":(exclude)*Test.java",
		":(exclude)*Tests.java",
		":(exclude)vendor",
		":(exclude)vendor/**",
		":(exclude)node_modules",
		":(exclude)node_modules/**",
	}
	if len(got) != len(want) {
		t.Fatalf("len=%d want %d: %#v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("pat[%d]=%q want %q", i, got[i], want[i])
		}
	}
}
