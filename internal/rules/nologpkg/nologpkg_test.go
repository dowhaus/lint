package nologpkg_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/dowhaus/lint/internal/rules/nologpkg"
)

func TestNoLogPkg(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, nologpkg.Analyzer, "a")
}
