package analyzer

import (
	"go/ast"
	"go/token"
	"strconv"
)

type ResponseInfo struct {
	StatusCode int
	Type       string
}

func FindResponses(fn *ast.FuncDecl) []ResponseInfo {
	if fn == nil || fn.Body == nil {
		return nil
	}

	var responses []ResponseInfo

	ast.Inspect(fn.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}

		if selector.Sel.Name != "JSON" {
			return true
		}

		if len(call.Args) < 2 {
			return true
		}

		statusCode, ok := getIntegerValue(call.Args[0])
		if !ok {
			return true
		}

		responseType := getExpressionType(call.Args[1])

		responses = append(responses, ResponseInfo{
			StatusCode: statusCode,
			Type:       responseType,
		})

		return true
	})

	return responses
}

func getIntegerValue(expr ast.Expr) (int, bool) {
	lit, ok := expr.(*ast.BasicLit)
	if !ok {
		return 0, false
	}

	if lit.Kind != token.INT {
		return 0, false
	}

	value, err := strconv.Atoi(lit.Value)
	if err != nil {
		return 0, false
	}

	return value, true
}

func getExpressionType(expr ast.Expr) string {
	switch expr := expr.(type) {
	case *ast.CompositeLit:
		return getTypeName(expr.Type)

	case *ast.Ident:
		return expr.Name

	case *ast.CallExpr:
		return getTypeName(expr.Fun)

	default:
		return ""
	}
}
