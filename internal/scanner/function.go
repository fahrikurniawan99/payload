package scanner

import (
	"go/ast"
	"go/parser"
	"go/token"
)

func FindFunction(filename string, functionName string) (*ast.FuncDecl, error) {
	fset := token.NewFileSet()

	file, err := parser.ParseFile(
		fset,
		filename,
		nil,
		0,
	)
	if err != nil {
		return nil, err
	}

	var result *ast.FuncDecl

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}

		if fn.Name.Name == functionName {
			result = fn
			break
		}
	}

	return result, nil
}
