package coverage

import (
	"testing"

	"github.com/xhd2015/lines-annotation/compute"
	"github.com/xhd2015/lines-annotation/model"
	coverage_model "github.com/xhd2015/lines-annotation/model/coverage"
)

// A Java-style annotation has no block profile: a line is uncoverable because
// the AST says it carries no probe (a signature line) or it is blank. A method
// whose every line is like that - an abstract declaration, an empty body - has
// nothing a test could cover, and must stay out of the method denominator.
func TestComputeCoverageSummary_funcSkipsMethodsWithoutCoverableLines(t *testing.T) {
	project := &model.ProjectAnnotation{
		Files: model.FileAnnotationMapping{
			"A.java": {
				Lines: model.LineAnnotationMapping{
					// covered executable line
					2: {ExecLabels: model.StringSet{"": true}, CovInstrumentedByRuntime: true},
					// uncovered executable line
					3: {CovInstrumentedByRuntime: true},
					// blank line
					4: {Empty: true},
					// signature of an abstract method: no probe at all
					5: {NotCovInstrumentedByAst: true},
				},
				Funcs: model.FuncAnnotationMapping{
					"2:5-4:2":  {Name: "run", Block: &model.Block{StartLine: 2, StartCol: 5, EndLine: 4, EndCol: 2}},
					"5:5-5:19": {Name: "draw", Block: &model.Block{StartLine: 5, StartCol: 5, EndLine: 5, EndCol: 19}},
				},
			},
		},
		Types: map[model.AnnotationType]bool{
			model.AnnotationType_FileFuncs:                    true,
			model.AnnotationType_LineExecLabels:               true,
			model.AnnotationType_LineCovInstrumentedByRuntime: true,
			model.AnnotationType_LineNotCovInstrumentedByAst:  true,
			model.AnnotationType_LineEmpty:                    true,
		},
	}
	compute.FuncID_ForLine(project)
	if got := project.Files["A.java"].Lines[5].FuncID; got != "5:5-5:19" {
		t.Fatalf("line 5 FuncID = %q, want the abstract method", got)
	}

	summary, err := ComputeCoverageSummaryChecked(project, &ComputeOptions{})
	if err != nil {
		t.Fatalf("ComputeCoverageSummaryChecked: %v", err)
	}
	all := summary[""]
	if all == nil {
		t.Fatalf("summary = %v, want the default label", summary)
	}
	funcDetail := all.Details[coverage_model.Mode_Func]
	if funcDetail == nil {
		t.Fatalf("summary has no func detail: %+v", all.Details)
	}
	if funcDetail.Total.Total != 1 || funcDetail.Total.Covered != 1 {
		t.Errorf("func coverage = %d/%d, want 1/1: only the method with a coverable line is counted",
			funcDetail.Total.Covered, funcDetail.Total.Total)
	}
}

// A method with an executable line that is not covered still counts, as
// uncovered: the denominator must not shrink to the covered methods only.
func TestComputeCoverageSummary_funcCountsUncoveredMethods(t *testing.T) {
	project := &model.ProjectAnnotation{
		Files: model.FileAnnotationMapping{
			"B.java": {
				Lines: model.LineAnnotationMapping{
					2: {CovInstrumentedByRuntime: true},
				},
				Funcs: model.FuncAnnotationMapping{
					"2:5-2:20": {Name: "left", Block: &model.Block{StartLine: 2, StartCol: 5, EndLine: 2, EndCol: 20}},
				},
			},
		},
		Types: map[model.AnnotationType]bool{
			model.AnnotationType_FileFuncs:                    true,
			model.AnnotationType_LineExecLabels:               true,
			model.AnnotationType_LineCovInstrumentedByRuntime: true,
		},
	}
	summary, err := ComputeCoverageSummaryChecked(project, &ComputeOptions{})
	if err != nil {
		t.Fatalf("ComputeCoverageSummaryChecked: %v", err)
	}
	funcDetail := summary[""].Details[coverage_model.Mode_Func]
	if funcDetail == nil {
		t.Fatalf("summary has no func detail")
	}
	if funcDetail.Total.Total != 1 || funcDetail.Total.Covered != 0 {
		t.Errorf("func coverage = %d/%d, want 0/1", funcDetail.Total.Covered, funcDetail.Total.Total)
	}
}

// Without comment facts (Java) the function code-exclusion chain must derive
// "nothing is excluded" instead of demanding an annotation the language never
// produces; it used to panic on MustHave(FuncCodeComments).
func TestComputeCoverageSummary_withoutFuncComments(t *testing.T) {
	project := &model.ProjectAnnotation{
		Files: model.FileAnnotationMapping{
			"C.java": {
				Lines: model.LineAnnotationMapping{
					2: {ExecLabels: model.StringSet{"": true}, CovInstrumentedByRuntime: true},
				},
				Funcs: model.FuncAnnotationMapping{
					"2:5-2:20": {Name: "m", Block: &model.Block{StartLine: 2, StartCol: 5, EndLine: 2, EndCol: 20}},
				},
			},
		},
		Types: map[model.AnnotationType]bool{
			model.AnnotationType_FileFuncs:                    true,
			model.AnnotationType_LineExecLabels:               true,
			model.AnnotationType_LineCovInstrumentedByRuntime: true,
		},
	}
	if _, err := ComputeCoverageSummaryChecked(project, &ComputeOptions{}); err != nil {
		t.Fatalf("ComputeCoverageSummaryChecked without func comments: %v", err)
	}
	if !project.Has(model.AnnotationType_FuncCodeExcluded) {
		t.Errorf("func code exclusion was not derived: %v", project.Types)
	}
}
