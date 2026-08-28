package analyzer

import "go/ast"

func FindVariableType(fn *ast.FuncDecl, variableName string) string {
	if fn == nil || fn.Body == nil {
		return ""
	}

	var variableType string

	ast.Inspect(fn.Body, func(n ast.Node) bool {
		decl, ok := n.(*ast.DeclStmt)
		if !ok {
			return true
		}

		genDecl, ok := decl.Decl.(*ast.GenDecl)
		if !ok {
			return true
		}

		for _, spec := range genDecl.Specs {
			valueSpec, ok := spec.(*ast.ValueSpec)
			if !ok || valueSpec.Type == nil {
				continue
			}

			for _, name := range valueSpec.Names {
				if name.Name != variableName {
					continue
				}

				if ident, ok := valueSpec.Type.(*ast.Ident); ok {
					variableType = ident.Name
				}
			}
		}

		return true
	})

	return variableType
}
