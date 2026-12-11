// Package noblankerr defines an analyzer that forbids discarding error values via blank assignment.
package noblankerr

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/dowhaus/lint/internal/nolint"
)

// Analyzer flags blank identifier assignments of error values in non-test Go files.
var Analyzer = &analysis.Analyzer{
	Name: "noblankerr",
	Doc:  "disallow discarding error values with blank assignments (_ = err)",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	errorType := types.Universe.Lookup("error").Type()

	for _, f := range pass.Files {
		if ast.IsGenerated(f) {
			continue
		}
		if strings.HasSuffix(pass.Fset.Position(f.Pos()).Filename, "_test.go") {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			stmt, ok := n.(*ast.AssignStmt)
			if !ok {
				return true
			}
			for i, lhs := range stmt.Lhs {
				id, ok := lhs.(*ast.Ident)
				if !ok || id.Name != "_" {
					continue
				}
				if nolint.Suppressed(pass.Fset, pass.Files, id.Pos(), "noblankerr") {
					continue
				}
				rhsType := assignedType(pass.TypesInfo, stmt.Rhs, i)
				if isErrorType(rhsType, errorType) {
					pass.Reportf(id.Pos(), "do not discard error with blank identifier; handle or log it")
				}
			}
			return true
		})
	}
	return nil, nil
}

func assignedType(info *types.Info, rhs []ast.Expr, idx int) types.Type {
	if len(rhs) == 1 {
		t := info.TypeOf(rhs[0])
		if tuple, ok := t.(*types.Tuple); ok {
			return tuple.At(idx).Type()
		}
		return t
	}
	return info.TypeOf(rhs[idx])
}

func isErrorType(t, errorType types.Type) bool {
	return t != nil && !types.Identical(t, types.Typ[types.UntypedNil]) && types.AssignableTo(t, errorType)
}
