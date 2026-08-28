package analyzer

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

type RequestInfo struct {
	Variable string
	Type     string
}

func AnalyzeRequest(fn *ast.FuncDecl) *RequestInfo {
	if fn == nil {
		return nil
	}

	variable := FindRequestVariable(fn)

	if variable == "" {
		return nil
	}

	requestType := FindVariableType(fn, variable)

	if requestType == "" {
		return nil
	}

	return &RequestInfo{
		Variable: variable,
		Type:     requestType,
	}
}

func TestAnalyzeRequest(t *testing.T) {
	src := `
package example

type Context struct{}

func (c *Context) BindJSON(v interface{}) {}

type CreateUserRequest struct {
	Name string
}

func createUser(c *Context) {
	var req CreateUserRequest

	c.BindJSON(&req)
}
`

	fset := token.NewFileSet()

	file, err := parser.ParseFile(
		fset,
		"example.go",
		src,
		0,
	)
	if err != nil {
		t.Fatal(err)
	}

	var fn *ast.FuncDecl

	for _, decl := range file.Decls {
		if f, ok := decl.(*ast.FuncDecl); ok && f.Name.Name == "createUser" {
			fn = f
		}
	}

	request := AnalyzeRequest(fn)

	if request == nil {
		t.Fatal("expected request info, got nil")
	}

	if request.Variable != "req" {
		t.Fatalf(
			"expected variable req, got %q",
			request.Variable,
		)
	}

	if request.Type != "CreateUserRequest" {
		t.Fatalf(
			"expected type CreateUserRequest, got %q",
			request.Type,
		)
	}
}
