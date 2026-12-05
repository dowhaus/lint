package nosetmap_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/dowhaus/lint/internal/rules/nosetmap"
)

func TestNoSetMap(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, nosetmap.Analyzer, "a", "github.com/dowhaus/sets")
}
