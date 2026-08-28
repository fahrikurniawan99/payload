package analyzer

import (
	"go/ast"
	"strings"

	"github.com/fahrikurniawan99/payload/internal/model"
)

func FindHeaderParameters(fn *ast.FuncDecl) []model.Parameter {
	if fn == nil || fn.Body == nil {
		return nil
	}

	var parameters []model.Parameter

	ast.Inspect(fn.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}

		if selector.Sel.Name != "GetHeader" {
			return true
		}

		if len(call.Args) == 0 {
			return true
		}

		literal, ok := call.Args[0].(*ast.BasicLit)
		if !ok {
			return true
		}

		name := strings.Trim(literal.Value, `"`)

		if name == "" {
			return true
		}

		parameters = append(parameters, model.Parameter{
			Name:     name,
			In:       "header",
			Type:     "string",
			Required: false,
		})

		return true
	})

	return parameters
}
