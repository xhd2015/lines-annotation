package compute

import (
	"testing"

	"github.com/xhd2015/lines-annotation/model"
)

func TestLineUncoverable_goBlocks(t *testing.T) {
	if !LineUncoverableWithBlocks(&model.LineAnnotation{Empty: true, BlockID: "b"}, true) {
		t.Fatal("empty is uncoverable")
	}
	if !LineUncoverableWithBlocks(&model.LineAnnotation{BlockID: ""}, true) {
		t.Fatal("missing block is uncoverable when the project has blocks")
	}
	if LineUncoverableWithBlocks(&model.LineAnnotation{BlockID: "b"}, true) {
		t.Fatal("a block line is coverable")
	}
}

func TestLineUncoverable_legacyStaysGoSemantics(t *testing.T) {
	if !LineUncoverable(&model.LineAnnotation{BlockID: ""}) {
		t.Fatal("legacy single-arg call keeps the Go default (hasBlocks=true)")
	}
	if LineUncoverable(&model.LineAnnotation{BlockID: "b"}) {
		t.Fatal("a block line is coverable")
	}
}

func TestLineUncoverable_javaNoBlocks(t *testing.T) {
	if LineUncoverableWithBlocks(&model.LineAnnotation{}, false) {
		t.Fatal("without blocks, a plain line must not be uncoverable")
	}
	if !LineUncoverableWithBlocks(&model.LineAnnotation{NotCovInstrumented: true}, false) {
		t.Fatal("notCovInstrumented is uncoverable")
	}
	if !LineUncoverableWithBlocks(&model.LineAnnotation{Empty: true}, false) {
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

func TestUncoverable_ForLine_goProject(t *testing.T) {
	project := &model.ProjectAnnotation{
		Types: map[model.AnnotationType]bool{model.AnnotationType_Blocks: true},
		Files: model.FileAnnotationMapping{
			"a.go": {
				Lines: model.LineAnnotationMapping{
					1: {BlockID: "b1"},
					2: {},
				},
			},
		},
	}
	Uncoverable_ForLine(project)
	if project.Files["a.go"].Lines[1].Uncoverable {
		t.Fatal("block line stays coverable")
	}
	if !project.Files["a.go"].Lines[2].Uncoverable {
		t.Fatal("Go without a block is uncoverable")
	}
}
