package main

import (
	"golang.org/x/tools/go/analysis/multichecker"

	"github.com/dowhaus/lint"
)

func main() {
	multichecker.Main(lint.Analyzers()...)
}
