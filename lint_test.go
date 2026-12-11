package lint_test

import (
	"slices"
	"testing"

	"github.com/dowhaus/lint"
)

func TestAnalyzers(t *testing.T) {
	got := lint.Analyzers()
	names := make([]string, 0, len(got))
	for _, a := range got {
		names = append(names, a.Name)
	}
	slices.Sort(names)
	want := []string{"noblankerr", "noinit", "nologpkg", "nosetmap"}
	if !slices.Equal(names, want) {
		t.Fatalf("got analyzers %v, want %v", names, want)
	}
}
