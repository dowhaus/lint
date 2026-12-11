// Package lint aggregates static analyzers enforcing dowhaus Go conventions.
package lint

import (
	"golang.org/x/tools/go/analysis"

	"github.com/dowhaus/lint/internal/rules/noblankerr"
	"github.com/dowhaus/lint/internal/rules/noinit"
	"github.com/dowhaus/lint/internal/rules/nologpkg"
	"github.com/dowhaus/lint/internal/rules/nosetmap"
)

// Analyzers returns all dowhaus custom analysis.Analyzer checks.
func Analyzers() []*analysis.Analyzer {
	return []*analysis.Analyzer{
		nosetmap.Analyzer,
		noinit.Analyzer,
		nologpkg.Analyzer,
		noblankerr.Analyzer,
	}
}
