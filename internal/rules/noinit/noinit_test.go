package noinit_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/dowhaus/lint/internal/rules/noinit"
)

func TestNoInit(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, noinit.Analyzer, "a", "b")
}
