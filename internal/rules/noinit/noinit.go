// Package noinit provides an analyzer that disallows func init() declarations.
package noinit

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/dowhaus/lint/internal/nolint"
)

// Analyzer flags func init() declarations.
var Analyzer = &analysis.Analyzer{
	Name: "noinit",
	Doc:  "disallow func init() declarations",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range pass.Files {
		if ast.IsGenerated(f) {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if fn, ok := n.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "init" {
				if !nolint.Suppressed(pass.Fset, pass.Files, fn.Pos(), "noinit") {
					pass.Reportf(fn.Pos(), "do not use init(); wire dependencies explicitly")
				}
			}
			return true
		})
	}
	return nil, nil
}
