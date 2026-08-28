package analyzer

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestFindRequestVariable(t *testing.T) {
	src := `
package example

type Context struct{}

func (c *Context) BindJSON(v interface{}) {}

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

	variable := FindRequestVariable(fn)

	if variable != "req" {
		t.Fatalf(
			"expected req, got %q",
			variable,
		)
	}
}

func TestParseStructFields(t *testing.T) {
	src := `
package example

type CreateUserRequest struct {
	Name  string ` + "`json:\"name\" binding:\"required\"`" + `
	Email string ` + "`json:\"email\"`" + `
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

	structType := FindStruct(file, "CreateUserRequest")

	if structType == nil {
		t.Fatal("expected struct, got nil")
	}

	fields := ParseStructFields(structType)

	if len(fields) != 2 {
		t.Fatalf(
			"expected 2 fields, got %d",
			len(fields),
		)
	}

	if fields[0].Name != "Name" {
		t.Fatalf(
			"expected Name, got %q",
			fields[0].Name,
		)
	}

	if fields[0].Type != "string" {
		t.Fatalf(
			"expected string, got %q",
			fields[0].Type,
		)
	}

	if fields[0].JSONName != "name" {
		t.Fatalf(
			"expected JSON name name, got %q",
			fields[0].JSONName,
		)
	}

	if fields[1].JSONName != "email" {
		t.Fatalf(
			"expected JSON name email, got %q",
			fields[1].JSONName,
		)
	}

	if !fields[0].Required {
		t.Fatal("expected Name to be required")
	}

	if fields[1].Required {
		t.Fatal("expected Email to be optional")
	}
}

func TestBuildSchema(t *testing.T) {
	fields := []FieldInfo{
		{
			Name:     "Name",
			JSONName: "name",
			Type:     "string",
			Required: true,
		},
		{
			Name:     "Email",
			JSONName: "email",
			Type:     "string",
			Required: false,
		},
	}

	schema := BuildSchema("CreateUserRequest", fields)

	if schema == nil {
		t.Fatal("expected schema, got nil")
	}

	if schema.Name != "CreateUserRequest" {
		t.Fatalf(
			"expected CreateUserRequest, got %q",
			schema.Name,
		)
	}

	if schema.Type != "object" {
		t.Fatalf(
			"expected object, got %q",
			schema.Type,
		)
	}

	if len(schema.Properties) != 2 {
		t.Fatalf(
			"expected 2 properties, got %d",
			len(schema.Properties),
		)
	}

	if schema.Properties[0].Name != "name" {
		t.Fatalf(
			"expected name, got %q",
			schema.Properties[0].Name,
		)
	}

	if !schema.Properties[0].Required {
		t.Fatal("expected name to be required")
	}

	if schema.Properties[1].Required {
		t.Fatal("expected email to be optional")
	}
}

func TestAnalyzeRequestSchema(t *testing.T) {
	src := `
package example

type Context struct{}

func (c *Context) BindJSON(v interface{}) {}

type CreateUserRequest struct {
	Name  string ` + "`json:\"name\" binding:\"required\"`" + `
	Email string ` + "`json:\"email\"`" + `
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

	schema := AnalyzeRequestSchema(fn, file)

	if schema == nil {
		t.Fatal("expected schema, got nil")
	}

	if schema.Name != "CreateUserRequest" {
		t.Fatalf(
			"expected CreateUserRequest, got %q",
			schema.Name,
		)
	}

	if len(schema.Properties) != 2 {
		t.Fatalf(
			"expected 2 properties, got %d",
			len(schema.Properties),
		)
	}

	if schema.Properties[0].Name != "name" {
		t.Fatalf(
			"expected name, got %q",
			schema.Properties[0].Name,
		)
	}

	if !schema.Properties[0].Required {
		t.Fatal("expected name to be required")
	}
}

func TestFindResponses(t *testing.T) {
	src := `
package example

type Context struct{}

func (c *Context) JSON(code int, obj interface{}) {}

type User struct {
	ID   string
	Name string
}

func createUser(c *Context) {
	c.JSON(201, User{
		ID:   "1",
		Name: "John",
	})

	c.JSON(400, User{})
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

	responses := FindResponses(fn)

	if len(responses) != 2 {
		t.Fatalf(
			"expected 2 responses, got %d",
			len(responses),
		)
	}

	if responses[0].StatusCode != 201 {
		t.Fatalf(
			"expected status 201, got %d",
			responses[0].StatusCode,
		)
	}

	if responses[0].Type != "User" {
		t.Fatalf(
			"expected User, got %q",
			responses[0].Type,
		)
	}

	if responses[1].StatusCode != 400 {
		t.Fatalf(
			"expected status 400, got %d",
			responses[1].StatusCode,
		)
	}
}

func TestProjectResolveStruct(t *testing.T) {
	src := `
package example

type CreateUserRequest struct {
	Name string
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

	var structDecl *ast.StructType

	for _, decl := range file.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}

		for _, spec := range genDecl.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}

			if typeSpec.Name.Name != "CreateUserRequest" {
				continue
			}

			structDecl, ok = typeSpec.Type.(*ast.StructType)
		}
	}

	if structDecl == nil {
		t.Fatal("expected struct declaration")
	}

	project := NewProject()

	project.Structs["CreateUserRequest"] = ParsedStruct{
		Name: "CreateUserRequest",
		File: "example.go",
		Decl: structDecl,
	}

	result := project.ResolveStruct("CreateUserRequest")

	if result == nil {
		t.Fatal("expected struct, got nil")
	}

	if result.Name != "CreateUserRequest" {
		t.Fatalf(
			"expected CreateUserRequest, got %q",
			result.Name,
		)
	}

	if result.File != "example.go" {
		t.Fatalf(
			"expected example.go, got %q",
			result.File,
		)
	}

	if result.Decl == nil {
		t.Fatal("expected AST declaration")
	}
}

func TestAnalyzeType(t *testing.T) {
	src := `
package example

type User struct {
	ID string
}

type Response struct {
	Users []User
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

	var responseStruct *ast.StructType

	for _, decl := range file.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}

		for _, spec := range genDecl.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}

			if typeSpec.Name.Name != "Response" {
				continue
			}

			responseStruct, ok = typeSpec.Type.(*ast.StructType)
		}
	}

	if responseStruct == nil {
		t.Fatal("expected Response struct")
	}

	field := responseStruct.Fields.List[0]

	typeInfo := AnalyzeType(field.Type)

	if typeInfo.Kind != "array" {
		t.Fatalf(
			"expected array, got %q",
			typeInfo.Kind,
		)
	}

	if typeInfo.Element == nil {
		t.Fatal("expected element type")
	}

	if typeInfo.Element.Name != "User" {
		t.Fatalf(
			"expected User, got %q",
			typeInfo.Element.Name,
		)
	}
}

func TestBuildRecursiveSchema(t *testing.T) {
	src := `
package example

type User struct {
	ID   string ` + "`json:\"id\"`" + `
	Name string ` + "`json:\"name\"`" + `
}

type GetUsersResponse struct {
	Users []User ` + "`json:\"users\"`" + `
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

	project := NewProject()

	// Register User
	var userStruct *ast.StructType
	var responseStruct *ast.StructType

	for _, decl := range file.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}

		for _, spec := range genDecl.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}

			structType, ok := typeSpec.Type.(*ast.StructType)
			if !ok {
				continue
			}

			switch typeSpec.Name.Name {
			case "User":
				userStruct = structType

			case "GetUsersResponse":
				responseStruct = structType
			}
		}
	}

	project.Structs["User"] = ParsedStruct{
		Name: "User",
		File: "example.go",
		Decl: userStruct,
	}

	project.Structs["GetUsersResponse"] = ParsedStruct{
		Name: "GetUsersResponse",
		File: "example.go",
		Decl: responseStruct,
	}

	fields := ParseStructFields(responseStruct)

	schema := BuildRecursiveSchema(
		project,
		"GetUsersResponse",
		fields,
	)

	if schema == nil {
		t.Fatal("expected schema")
	}

	if len(schema.Properties) != 1 {
		t.Fatalf(
			"expected 1 property, got %d",
			len(schema.Properties),
		)
	}

	users := schema.Properties[0]

	if users.Name != "users" {
		t.Fatalf(
			"expected users, got %q",
			users.Name,
		)
	}

	if users.Type != "array" {
		t.Fatalf(
			"expected array, got %q",
			users.Type,
		)
	}

	if users.Schema == nil {
		t.Fatal("expected nested User schema")
	}

	if users.Schema.Name != "User" {
		t.Fatalf(
			"expected User, got %q",
			users.Schema.Name,
		)
	}

	if len(users.Schema.Properties) != 2 {
		t.Fatalf(
			"expected 2 User properties, got %d",
			len(users.Schema.Properties),
		)
	}
}

func TestStatusDescription(t *testing.T) {
	tests := []struct {
		code int
		want string
	}{
		{200, "OK"},
		{201, "Created"},
		{204, "No Content"},
		{400, "Bad Request"},
		{404, "Not Found"},
		{500, "Internal Server Error"},
	}

	for _, tt := range tests {
		got := StatusDescription(tt.code)

		if got != tt.want {
			t.Fatalf(
				"status %d: expected %q, got %q",
				tt.code,
				tt.want,
				got,
			)
		}
	}
}

func TestFindPathParameters(t *testing.T) {
	parameters := FindPathParameters(
		"/api/v1/users/:id",
	)

	if len(parameters) != 1 {
		t.Fatalf(
			"expected 1 parameter, got %d",
			len(parameters),
		)
	}

	param := parameters[0]

	if param.Name != "id" {
		t.Fatalf(
			"expected id, got %q",
			param.Name,
		)
	}

	if param.In != "path" {
		t.Fatalf(
			"expected path, got %q",
			param.In,
		)
	}

	if param.Type != "string" {
		t.Fatalf(
			"expected string, got %q",
			param.Type,
		)
	}

	if !param.Required {
		t.Fatal("expected path parameter to be required")
	}
}

func TestFindQueryParameters(t *testing.T) {
	src := `
package example

type Context struct{}

func (c *Context) Query(name string) string {
	return ""
}

func (c *Context) DefaultQuery(name string, value string) string {
	return ""
}

func getUsers(c *Context) {
	page := c.Query("page")
	limit := c.DefaultQuery("limit", "10")

	_ = page
	_ = limit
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
		if f, ok := decl.(*ast.FuncDecl); ok && f.Name.Name == "getUsers" {
			fn = f
		}
	}

	parameters := FindQueryParameters(fn)

	if len(parameters) != 2 {
		t.Fatalf(
			"expected 2 parameters, got %d",
			len(parameters),
		)
	}

	if parameters[0].Name != "page" {
		t.Fatalf(
			"expected page, got %q",
			parameters[0].Name,
		)
	}

	if parameters[0].In != "query" {
		t.Fatalf(
			"expected query, got %q",
			parameters[0].In,
		)
	}

	if parameters[1].Name != "limit" {
		t.Fatalf(
			"expected limit, got %q",
			parameters[1].Name,
		)
	}
}

func TestFindHeaderParameters(t *testing.T) {
	src := `
package example

type Context struct{}

func (c *Context) GetHeader(name string) string {
	return ""
}

func getUsers(c *Context) {
	auth := c.GetHeader("Authorization")
	contentType := c.GetHeader("Content-Type")

	_ = auth
	_ = contentType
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
		if f, ok := decl.(*ast.FuncDecl); ok && f.Name.Name == "getUsers" {
			fn = f
		}
	}

	parameters := FindHeaderParameters(fn)

	if len(parameters) != 2 {
		t.Fatalf(
			"expected 2 parameters, got %d",
			len(parameters),
		)
	}

	if parameters[0].Name != "Authorization" {
		t.Fatalf(
			"expected Authorization, got %q",
			parameters[0].Name,
		)
	}

	if parameters[0].In != "header" {
		t.Fatalf(
			"expected header, got %q",
			parameters[0].In,
		)
	}

	if parameters[1].Name != "Content-Type" {
		t.Fatalf(
			"expected Content-Type, got %q",
			parameters[1].Name,
		)
	}
}
