package merge

import (
	"testing"

	"github.com/xhd2015/lines-annotation/model"
)

// Both probe facts must survive a union, otherwise the runtime override is lost
// whenever a static annotation is merged into a profile.
func TestMergeLine_unionsProbeFacts(t *testing.T) {
	tests := []struct {
		name string
		dst  *model.LineAnnotation
		src  *model.LineAnnotation
		want func(*model.LineAnnotation) bool
	}{
		{
			name: "ast fact on dst only",
			dst:  &model.LineAnnotation{NotCovInstrumentedByAst: true},
			src:  &model.LineAnnotation{},
			want: func(l *model.LineAnnotation) bool { return l.NotCovInstrumentedByAst },
		},
		{
			name: "ast fact on src only",
			dst:  &model.LineAnnotation{},
			src:  &model.LineAnnotation{NotCovInstrumentedByAst: true},
			want: func(l *model.LineAnnotation) bool { return l.NotCovInstrumentedByAst },
		},
		{
			name: "runtime fact on src only",
			dst:  &model.LineAnnotation{NotCovInstrumentedByAst: true},
			src:  &model.LineAnnotation{CovInstrumentedByRuntime: true},
			want: func(l *model.LineAnnotation) bool {
				return l.CovInstrumentedByRuntime && l.NotCovInstrumentedByAst
			},
		},
		{
			name: "runtime fact on dst only",
			dst:  &model.LineAnnotation{CovInstrumentedByRuntime: true},
			src:  &model.LineAnnotation{NotCovInstrumentedByAst: true},
			want: func(l *model.LineAnnotation) bool { return l.CovInstrumentedByRuntime },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			MergeLine(tt.dst, tt.src)
			if !tt.want(tt.dst) {
				t.Fatalf("merged line = %+v", tt.dst)
			}
		})
	}
}

// The mapping-level merge must not drop the flags when one side is absent.
func TestMergeLines_keepsFlagsAcrossMappings(t *testing.T) {
	dst := model.LineAnnotationMapping{1: {NotCovInstrumentedByAst: true}}
	src := model.LineAnnotationMapping{1: {CovInstrumentedByRuntime: true}}
	MergeLines(dst, src)
	got := dst[1]
	if !got.NotCovInstrumentedByAst || !got.CovInstrumentedByRuntime {
		t.Fatalf("merged = %+v", got)
	}
}
