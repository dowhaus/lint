// Package nologpkg provides an analyzer that disallows importing the stdlib log package.
package nologpkg

import (
	"go/ast"
	"strconv"

	"golang.org/x/tools/go/analysis"

	"github.com/dowhaus/lint/internal/nolint"
)

// Analyzer flags imports of the stdlib "log" package in favor of "log/slog".
var Analyzer = &analysis.Analyzer{
	Name: "nologpkg",
	Doc:  `disallow importing the stdlib "log" package; use "log/slog" instead`,
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range pass.Files {
		if ast.IsGenerated(f) {
			continue
		}
		for _, imp := range f.Imports {
			p, err := strconv.Unquote(imp.Path.Value)
			if err == nil && p == "log" && !nolint.Suppressed(pass.Fset, pass.Files, imp.Pos(), "nologpkg") {
				pass.Reportf(imp.Pos(), `use "log/slog" instead of "log"`)
			}
		}
	}
	return nil, nil
}
