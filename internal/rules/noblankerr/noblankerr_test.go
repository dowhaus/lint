package noblankerr_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/dowhaus/lint/internal/rules/noblankerr"
)

func TestAnalyzer(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, noblankerr.Analyzer, "a")
}
