package model

type LineNum int64

type LineAnnotation struct {
	OldLine int64   `json:"oldLine,omitempty"` // if 0 or undefined, no oldLine. only effective when not changed
	Changed bool    `json:"changed,omitempty"` // is this line changed
	BlockID BlockID `json:"blockID,omitempty"` // related blockID, can not be zero
	Empty   bool    `json:"empty,omitempty"`   // is this an empty line

	// NotCovInstrumentedByAst is what a source AST analysis concluded: the line
	// has source tokens but no probe (package/import, type headers, method
	// signatures, empty bodies, compile-time constant fields). It can be wrong:
	// compiler artifacts such as an implicit default constructor put a line
	// number on the type declaration. Orthogonal to Empty.
	NotCovInstrumentedByAst bool `json:"notCovInstrumentedByAst,omitempty"`

	// CovInstrumentedByRuntime is runtime evidence (a JaCoCo LINE entry) that
	// this line does carry bytecode. It outranks NotCovInstrumentedByAst,
	// which is only a static prediction.
	CovInstrumentedByRuntime bool `json:"covInstrumentedByRuntime,omitempty"`

	// Labels tells what code sets this line matches
	// a map to make merge easier
	Labels StringSet `json:"labels,omitempty"`

	// ExecLabels is the set of labels collected by runtime execution
	ExecLabels StringSet `json:"execLabels,omitempty"`

	// CoverageLabels true->has cover, false->has no cover
	// examples: ALL:true, RC:true|false
	// NOTE: it's not a StringSet, its just a map derived from Labels & ExecLabels and other options
	CoverageLabels map[string]bool `json:"coverageLabels,omitempty"`

	FuncID FuncID `json:"funcID,omitempty"`

	// Uncoverable is derived: Empty, else !CovInstrumentedByRuntime &&
	// NotCovInstrumentedByAst, else (hasBlocks && BlockID=="").
	Uncoverable bool `json:"uncoverable,omitempty"`

	Code *CodeAnnotation `json:"code,omitempty"`

	Remark *Remark `json:"remark,omitempty"`

	LineDataType string      `json:"lineDataType,omitempty"`
	LineData     interface{} `json:"lineData,omitempty"` // extra line data
}
