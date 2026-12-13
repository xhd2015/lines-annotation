package compute

import (
	"testing"

	"github.com/xhd2015/lines-annotation/model"
)

func TestLineUncoverable_goBlocks(t *testing.T) {
	if !LineUncoverable(&model.LineAnnotation{Empty: true, BlockID: "b"}, true) {
		t.Fatal("empty is uncoverable")
	}
	if !LineUncoverable(&model.LineAnnotation{BlockID: ""}, true) {
		t.Fatal("missing block is uncoverable when the project has blocks")
	}
	if LineUncoverable(&model.LineAnnotation{BlockID: "b"}, true) {
		t.Fatal("a block line is coverable")
	}
}

func TestLineUncoverable_javaNoBlocks(t *testing.T) {
	if LineUncoverable(&model.LineAnnotation{}, false) {
		t.Fatal("without blocks, a plain line must not be uncoverable")
	}
	if !LineUncoverable(&model.LineAnnotation{NotCovInstrumented: true}, false) {
		t.Fatal("notCovInstrumented is uncoverable")
	}
	if !LineUncoverable(&model.LineAnnotation{Empty: true}, false) {
		t.Fatal("empty is uncoverable")
	}
}

func TestUncoverable_ForLine_javaProject(t *testing.T) {
	project := &model.ProjectAnnotation{
		Files: model.FileAnnotationMapping{
			"A.java": {
				Lines: model.LineAnnotationMapping{
					1: {NotCovInstrumented: true},
					2: {},
					3: {Empty: true},
				},
			},
		},
	}
	Uncoverable_ForLine(project)
	if !project.Files["A.java"].Lines[1].Uncoverable {
		t.Fatal("import-like line")
	}
	if project.Files["A.java"].Lines[2].Uncoverable {
		t.Fatal("executable line must stay coverable without blocks")
	}
	if !project.Files["A.java"].Lines[3].Uncoverable {
		t.Fatal("empty line")
	}
}
