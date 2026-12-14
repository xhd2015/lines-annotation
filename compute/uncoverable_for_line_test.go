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

func TestLineUncoverable_astOnly(t *testing.T) {
	if LineUncoverableWithBlocks(&model.LineAnnotation{}, false) {
		t.Fatal("without blocks, a plain line must not be uncoverable")
	}
	if !LineUncoverableWithBlocks(&model.LineAnnotation{NotCovInstrumentedByAst: true}, false) {
		t.Fatal("an AST no-probe line is uncoverable while no runtime evidence exists")
	}
	if !LineUncoverableWithBlocks(&model.LineAnnotation{Empty: true}, false) {
		t.Fatal("empty is uncoverable")
	}
}

// A JaCoCo LINE entry proves the line carries bytecode, so the AST prediction
// must not remove it from the denominator.
func TestLineUncoverable_runtimeOutranksAst(t *testing.T) {
	both := &model.LineAnnotation{
		NotCovInstrumentedByAst:  true,
		CovInstrumentedByRuntime: true,
	}
	if LineUncoverableWithBlocks(both, false) {
		t.Fatal("runtime evidence must outrank the AST prediction")
	}
	runtimeOnly := &model.LineAnnotation{CovInstrumentedByRuntime: true}
	if LineUncoverableWithBlocks(runtimeOnly, false) {
		t.Fatal("a runtime instrumental line is coverable")
	}
}

// An XML report never lists a blank or comment-only line, so empty stays the
// highest precedence even if both flags were somehow set.
func TestLineUncoverable_emptyOutranksRuntime(t *testing.T) {
	line := &model.LineAnnotation{Empty: true, CovInstrumentedByRuntime: true}
	if !LineUncoverableWithBlocks(line, false) {
		t.Fatal("empty must outrank runtime evidence")
	}
}

// The runtime flag must not disturb the Go funnel.
func TestLineUncoverable_runtimeDoesNotOverrideBlocks(t *testing.T) {
	line := &model.LineAnnotation{CovInstrumentedByRuntime: true, BlockID: ""}
	if LineUncoverableWithBlocks(line, true) {
		t.Fatal("runtime evidence says the line has bytecode, so it is coverable")
	}
}

func TestUncoverable_ForLine_javaProject(t *testing.T) {
	project := &model.ProjectAnnotation{
		Files: model.FileAnnotationMapping{
			"A.java": {
				Lines: model.LineAnnotationMapping{
					1: {NotCovInstrumentedByAst: true},                                 // import
					2: {},                                                              // executable
					3: {Empty: true},                                                   // blank
					4: {NotCovInstrumentedByAst: true, CovInstrumentedByRuntime: true}, // type declaration
				},
			},
		},
	}
	Uncoverable_ForLine(project)
	lines := project.Files["A.java"].Lines
	if !lines[1].Uncoverable {
		t.Fatal("import-like line stays out of the denominator")
	}
	if lines[2].Uncoverable {
		t.Fatal("executable line must stay coverable without blocks")
	}
	if !lines[3].Uncoverable {
		t.Fatal("empty line")
	}
	if lines[4].Uncoverable {
		t.Fatal("runtime evidence brings the type-declaration line back")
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
