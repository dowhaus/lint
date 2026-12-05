// Package nolint checks inline comment suppression directives for custom analyzers.
package nolint

import (
	"go/ast"
	"go/token"
	"slices"
	"strings"
)

// Suppressed reports whether pos is suppressed by a //nolint comment matching rule
// (or //nolint / //nolint:all) on the same line or the immediately preceding line.
func Suppressed(fset *token.FileSet, files []*ast.File, pos token.Pos, rule string) bool {
	if !pos.IsValid() || fset == nil {
		return false
	}
	target := fset.Position(pos)
	for _, f := range files {
		if fset.Position(f.Pos()).Filename != target.Filename {
			continue
		}
		for _, cg := range f.Comments {
			for _, c := range cg.List {
				line := fset.Position(c.Pos()).Line
				if (line == target.Line || line == target.Line-1) && commentMatches(c.Text, rule) {
					return true
				}
			}
		}
		return false
	}
	return false
}

func commentMatches(text, rule string) bool {
	body := strings.TrimPrefix(strings.TrimSpace(text), "//")
	if inner, ok := strings.CutPrefix(body, "/*"); ok {
		body = strings.TrimSuffix(inner, "*/")
	}
	body = strings.TrimSpace(body)
	if body == "nolint" {
		return true
	}
	rest, ok := strings.CutPrefix(body, "nolint:")
	if !ok {
		return false
	}
	list, _, _ := strings.Cut(rest, "//")
	names := strings.Split(list, ",")
	for i := range names {
		names[i] = strings.TrimSpace(names[i])
	}
	return slices.Contains(names, "all") || slices.Contains(names, rule)
}
