package analyzer

import (
	"go/ast"
	"strings"

	"github.com/fahrikurniawan99/payload/internal/model"
)

func FindQueryParameters(fn *ast.FuncDecl) []model.Parameter {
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

		switch selector.Sel.Name {
		case "Query", "DefaultQuery", "GetQuery":
		default:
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
			In:       "query",
			Type:     "string",
			Required: false,
		})

		return true
	})

	return parameters
}
