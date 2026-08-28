package scanner

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"github.com/fahrikurniawan99/payload/internal/model"
)

type Scanner struct {
	groups map[string]string
}

func New() *Scanner {
	return &Scanner{
		groups: make(map[string]string),
	}
}

func (s *Scanner) ScanFile(filename string) ([]model.Endpoint, error) {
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

	var endpoints []model.Endpoint

	ast.Inspect(file, func(n ast.Node) bool {
		switch node := n.(type) {

		// Detect:
		// api := router.Group("/api/v1")
		case *ast.AssignStmt:
			s.handleAssignment(node)

		// Detect:
		// api.GET("/users", handler)
		case *ast.ExprStmt:
			endpoint, ok := s.parseRoute(node)
			if ok {
				endpoints = append(endpoints, endpoint)
			}
		}

		return true
	})

	return endpoints, nil
}

func (s *Scanner) handleAssignment(node *ast.AssignStmt) {
	if len(node.Lhs) != 1 || len(node.Rhs) != 1 {
		return
	}

	identifier, ok := node.Lhs[0].(*ast.Ident)
	if !ok {
		return
	}

	call, ok := node.Rhs[0].(*ast.CallExpr)
	if !ok {
		return
	}

	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return
	}

	if selector.Sel.Name != "Group" {
		return
	}

	if len(call.Args) != 1 {
		return
	}

	path, ok := call.Args[0].(*ast.BasicLit)
	if !ok {
		return
	}

	groupPath := strings.Trim(path.Value, `"`)

	// Check if this is a nested group.
	// Example:
	// users := api.Group("/users")
	if parent, exists := s.groups[selector.X.(*ast.Ident).Name]; exists {
		groupPath = joinPath(parent, groupPath)
	}

	s.groups[identifier.Name] = groupPath
}

func (s *Scanner) parseRoute(node *ast.ExprStmt) (model.Endpoint, bool) {
	call, ok := node.X.(*ast.CallExpr)
	if !ok {
		return model.Endpoint{}, false
	}

	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return model.Endpoint{}, false
	}

	method := strings.ToUpper(selector.Sel.Name)

	switch method {
	case "GET", "POST", "PUT", "PATCH", "DELETE":
	default:
		return model.Endpoint{}, false
	}

	if len(call.Args) < 1 {
		return model.Endpoint{}, false
	}

	path, ok := call.Args[0].(*ast.BasicLit)
	if !ok {
		return model.Endpoint{}, false
	}

	routePath := strings.Trim(path.Value, `"`)

	prefix := ""

	if identifier, ok := selector.X.(*ast.Ident); ok {
		prefix = s.groups[identifier.Name]
	}

	handler := ""

	if len(call.Args) >= 2 {
		handler = getHandlerName(call.Args[1])
	}

	return model.Endpoint{
		Method:  method,
		Path:    joinPath(prefix, routePath),
		Handler: handler,
	}, true
}

func getHandlerName(expr ast.Expr) string {
	switch handler := expr.(type) {
	case *ast.Ident:
		return handler.Name

	case *ast.SelectorExpr:
		return selectorName(handler)

	case *ast.FuncLit:
		return "anonymous"

	default:
		return ""
	}
}

func selectorName(expr *ast.SelectorExpr) string {
	switch x := expr.X.(type) {
	case *ast.Ident:
		return x.Name + "." + expr.Sel.Name

	default:
		return expr.Sel.Name
	}
}

func joinPath(prefix, path string) string {
	if prefix == "" {
		return path
	}

	if path == "" {
		return prefix
	}

	return strings.TrimRight(prefix, "/") +
		"/" +
		strings.TrimLeft(path, "/")
}

func (s *Scanner) ScanDirectory(root string) ([]model.Endpoint, error) {
	var endpoints []model.Endpoint

	err := filepath.Walk(root, func(
		path string,
		info os.FileInfo,
		err error,
	) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		if filepath.Ext(path) != ".go" {
			return nil
		}

		fileEndpoints, err := s.ScanFile(path)
		if err != nil {
			return err
		}

		endpoints = append(endpoints, fileEndpoints...)

		return nil
	})

	if err != nil {
		return nil, err
	}

	return endpoints, nil
}
