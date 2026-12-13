package filter

import (
	"github.com/xhd2015/lines-annotation/model/filter"
	"github.com/xhd2015/lines-annotation/model/lang"
)

func MakeFilter(profileLang lang.ProfileLanguage) *filter.Options {
	opts := &filter.Options{ExcludePathSegments: filter.DefaultExcludePathSegments()}
	if profileLang.IsGo() {
		opts.Suffix = []string{".go"}
		opts.ExcludeSuffix = []string{"_test.go"}
	} else if profileLang == lang.ProfileLanguage_Js {
		opts.Suffix = []string{".js", ".ts"}
	} else if profileLang == lang.ProfileLanguage_Java {
		// Java source only. Test classes follow the Maven/JUnit convention
		// (*Test.java / *Tests.java); src/test and target are the test tree and
		// Maven output, equivalent to Go's _test.go exclusion.
		opts.Suffix = []string{".java"}
		opts.ExcludeSuffix = []string{"Test.java", "Tests.java"}
		opts.Exclude = []string{"src/test", "target"}
	}
	return opts
}

// MakeProjectFilter intersects system/language rules with project rules.
func MakeProjectFilter(profileLang lang.ProfileLanguage, include, exclude []string) *filter.Options {
	opts := MakeFilter(profileLang)
	opts.Include = append([]string(nil), include...)
	// Language defaults (java: src/test, target) must survive an empty project
	// exclude list. Assigning over opts.Exclude dropped them and left only the
	// *Test.java suffix, which is exactly how test helpers and Maven output
	// leaked into a Java report.
	opts.Exclude = append(append([]string(nil), opts.Exclude...), exclude...)
	return opts
}
