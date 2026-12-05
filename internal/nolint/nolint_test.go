package nolint_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"github.com/dowhaus/lint/internal/nolint"
)

func TestSuppressed(t *testing.T) {
	fset := token.NewFileSet()
	srcOther := `package p
//nolint:nosetmap
var a int
`
	fOther, err := parser.ParseFile(fset, "other.go", srcOther, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}

	src := `package p

var plain int

//nolint:nosetmap // allowed here
var above int

var sameLine int //nolint:all

/*nolint*/
var blockComment int

// not a nolint comment
var regularComment int
`
	f, err := parser.ParseFile(fset, "target.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	files := []*ast.File{fOther, f}

	posOf := func(name string) token.Pos {
		for _, d := range f.Decls {
			if gd, ok := d.(*ast.GenDecl); ok {
				for _, spec := range gd.Specs {
					if vs, ok := spec.(*ast.ValueSpec); ok && vs.Names[0].Name == name {
						return vs.Pos()
					}
				}
			}
		}
		t.Fatalf("missing %s", name)
		return token.NoPos
	}

	if nolint.Suppressed(nil, files, posOf("plain"), "nosetmap") {
		t.Fatal("expected false for nil fset")
	}
	if nolint.Suppressed(fset, files, token.NoPos, "nosetmap") {
		t.Fatal("expected false for NoPos")
	}
	if nolint.Suppressed(fset, []*ast.File{fOther}, posOf("plain"), "nosetmap") {
		t.Fatal("expected false when target file is absent")
	}
	if nolint.Suppressed(fset, files, posOf("plain"), "nosetmap") {
		t.Fatal("expected false for plain var")
	}
	if !nolint.Suppressed(fset, files, posOf("above"), "nosetmap") {
		t.Fatal("expected true for comment on preceding line")
	}
	if nolint.Suppressed(fset, files, posOf("above"), "noinit") {
		t.Fatal("expected false for mismatched rule")
	}
	if !nolint.Suppressed(fset, files, posOf("sameLine"), "nosetmap") {
		t.Fatal("expected true for inline //nolint:all")
	}
	if !nolint.Suppressed(fset, files, posOf("blockComment"), "nosetmap") {
		t.Fatal("expected true for bare /*nolint*/")
	}
	if nolint.Suppressed(fset, files, posOf("regularComment"), "nosetmap") {
		t.Fatal("expected false for non-nolint comment")
	}
}
