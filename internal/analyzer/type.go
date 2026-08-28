package analyzer

import (
	"go/ast"
)

type TypeInfo struct {
	Kind    string
	Name    string
	Element *TypeInfo
}

func AnalyzeType(expr ast.Expr) *TypeInfo {
	switch expr := expr.(type) {
	case *ast.Ident:
		return &TypeInfo{
			Kind: "named",
			Name: expr.Name,
		}

	case *ast.ArrayType:
		return &TypeInfo{
			Kind:    "array",
			Element: AnalyzeType(expr.Elt),
		}

	case *ast.StarExpr:
		return &TypeInfo{
			Kind:    "pointer",
			Element: AnalyzeType(expr.X),
		}

	case *ast.MapType:
		return &TypeInfo{
			Kind: "map",
		}

	case *ast.SelectorExpr:
		return &TypeInfo{
			Kind: "selector",
			Name: expr.Sel.Name,
		}

	default:
		return &TypeInfo{
			Kind: "unknown",
		}
	}
}
