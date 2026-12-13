package compute

import "github.com/xhd2015/lines-annotation/model"

func EnsureUncoverable_ForLine(project *model.ProjectAnnotation) {
	if project.Has(model.AnnotationType_LineUncoverable) {
		return
	}
	Uncoverable_ForLine(project)
}

func Uncoverable_ForLine(project *model.ProjectAnnotation) {
	if project == nil {
		return
	}
	hasBlocks := projectHasBlocks(project)
	for _, fileData := range project.Files {
		for _, lineData := range fileData.Lines {
			lineData.Uncoverable = LineUncoverableWithBlocks(lineData, hasBlocks)
		}
	}
	project.Set(model.AnnotationType_LineUncoverable)
}

// LineUncoverable keeps the historical Go semantics: a line without a block is
// uncoverable. Callers that know whether the project carries blocks at all (a
// Java annotation never does) must use LineUncoverableWithBlocks instead.
func LineUncoverable(lineData *model.LineAnnotation) bool {
	return LineUncoverableWithBlocks(lineData, true)
}

// LineUncoverableWithBlocks is the denominator gate.
//
// Empty and NotCovInstrumented are language facts. BlockID=="" is only a
// missing-probe signal when the project actually has blocks (Go). Java has no
// blocks, so BlockID=="" must not make every line uncoverable.
func LineUncoverableWithBlocks(lineData *model.LineAnnotation, hasBlocks bool) bool {
	if lineData == nil {
		return false
	}
	if lineData.Empty || lineData.NotCovInstrumented {
		return true
	}
	if hasBlocks {
		return lineData.BlockID == ""
	}
	return false
}

func projectHasBlocks(project *model.ProjectAnnotation) bool {
	if project == nil {
		return false
	}
	return project.Has(model.AnnotationType_Blocks) || project.Has(model.AnnotationType_LineBlockID)
}

var excludedTypes = []model.CommentLabel{
	model.CommentLabels_Deprecated,
	model.CommentLabels_NoCov,
	model.CommentLabels_Unreachable,
}
