package _1_self_made_linter

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNoChannels(t *testing.T) {
	filesToCheck := []string{
		"./encrypt.go",
	}

	for _, relPath := range filesToCheck {
		absPath, err := filepath.Abs(relPath)
		require.NoError(t, err)

		fset := token.NewFileSet()
		node, err := parser.ParseFile(fset, absPath, nil, parser.AllErrors)
		require.NoError(t, err)

		ast.Inspect(node, func(n ast.Node) bool {
			if makeExpr, ok := n.(*ast.CallExpr); ok {
				if ident, ok := makeExpr.Fun.(*ast.Ident); ok && ident.Name == "make" {
					_, ok = makeExpr.Args[0].(*ast.ChanType)
					require.False(t, ok, "сhannels are prohibited in this assignment.")
				}
			}

			return true
		})
	}
}
