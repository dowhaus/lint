// Package nosetmap provides an analyzer that disallows naked map[K]struct{} and
// map[K]bool set maps outside github.com/dowhaus/sets.
package nosetmap

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/dowhaus/lint/internal/nolint"
)

// Analyzer flags naked set maps in packages other than github.com/dowhaus/sets.
var Analyzer = &analysis.Analyzer{
	Name: "nosetmap",
	Doc:  "disallow naked map[K]struct{} and map[K]bool sets outside github.com/dowhaus/sets",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	pkgPath := pass.Pkg.Path()
	if pkgPath == "github.com/dowhaus/sets" ||
		pkgPath == "github.com/dowhaus/sets_test" ||
		strings.HasPrefix(pkgPath, "github.com/dowhaus/sets/") {
		return nil, nil
	}

	for _, f := range pass.Files {
		if ast.IsGenerated(f) {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			mt, ok := n.(*ast.MapType)
			if !ok {
				return true
			}
			valType := pass.TypesInfo.TypeOf(mt.Value)
			if valType != nil && isSetValueType(valType) && !nolint.Suppressed(pass.Fset, pass.Files, mt.Pos(), "nosetmap") {
				fullType := pass.TypesInfo.TypeOf(mt)
				pass.Reportf(mt.Pos(), "use github.com/dowhaus/sets instead of %s", types.TypeString(fullType, types.RelativeTo(pass.Pkg)))
			}
			return true
		})
	}
	return nil, nil
}

func isSetValueType(t types.Type) bool {
	u := t.Underlying()
	if s, ok := u.(*types.Struct); ok && s.NumFields() == 0 {
		return true
	}
	if b, ok := u.(*types.Basic); ok && b.Kind() == types.Bool {
		return true
	}
	return false
}
