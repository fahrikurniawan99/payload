package analyzer

import (
	"go/ast"
)

func FindRequestVariable(fn *ast.FuncDecl) string {
	if fn == nil || fn.Body == nil {
		return ""
	}

	var requestVariable string

	ast.Inspect(fn.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}

		switch selector.Sel.Name {
		case "BindJSON", "ShouldBindJSON":
		default:
			return true
		}

		if len(call.Args) != 1 {
			return true
		}

		unary, ok := call.Args[0].(*ast.UnaryExpr)
		if !ok {
			return true
		}

		ident, ok := unary.X.(*ast.Ident)
		if !ok {
			return true
		}

		requestVariable = ident.Name

		return false
	})

	return requestVariable
}
