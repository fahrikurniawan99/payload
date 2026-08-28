package analyzer

import (
	"go/ast"
	"strconv"
	"strings"
)

type FieldInfo struct {
	Name     string
	JSONName string
	Type     string
	Required bool
	Expr     ast.Expr
}

func FindStruct(
	file *ast.File,
	structName string,
) *ast.StructType {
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

			if typeSpec.Name.Name != structName {
				continue
			}

			structType, ok := typeSpec.Type.(*ast.StructType)
			if !ok {
				continue
			}

			return structType
		}
	}

	return nil
}

func ParseStructFields(structType *ast.StructType) []FieldInfo {
	if structType == nil {
		return nil
	}

	var fields []FieldInfo

	for _, field := range structType.Fields.List {
		if len(field.Names) == 0 {
			continue
		}

		name := field.Names[0].Name

		typeName := getTypeName(field.Type)

		jsonName := name

		if field.Tag != nil {
			tag, err := strconv.Unquote(field.Tag.Value)
			if err == nil {
				jsonName = parseJSONTag(tag, name)
			}
		}

		required := false

		if field.Tag != nil {
			tag, err := strconv.Unquote(field.Tag.Value)
			if err == nil {
				jsonName = parseJSONTag(tag, name)
				required = parseRequiredTag(tag)
			}
		}

		fields = append(fields, FieldInfo{
			Name:     name,
			JSONName: jsonName,
			Type:     typeName,
			Required: required,
			Expr:     field.Type,
		})
	}

	return fields
}

func parseRequiredTag(tag string) bool {
	for _, part := range strings.Split(tag, " ") {
		if !strings.HasPrefix(part, "binding:") {
			continue
		}

		value := strings.TrimPrefix(part, "binding:")
		value = strings.Trim(value, `"`)

		for _, rule := range strings.Split(value, ",") {
			if rule == "required" {
				return true
			}
		}
	}

	return false
}

func parseJSONTag(tag string, fieldName string) string {
	for _, part := range strings.Split(tag, " ") {
		if !strings.HasPrefix(part, "json:") {
			continue
		}

		value := strings.TrimPrefix(part, "json:")
		value = strings.Trim(value, `"`)

		if value == "-" {
			return ""
		}

		if index := strings.Index(value, ","); index >= 0 {
			value = value[:index]
		}

		if value == "" {
			return fieldName
		}

		return value
	}

	return fieldName
}

func getTypeName(expr ast.Expr) string {
	switch expr := expr.(type) {
	case *ast.Ident:
		return expr.Name

	case *ast.ArrayType:
		return "[]" + getTypeName(expr.Elt)

	case *ast.StarExpr:
		return "*" + getTypeName(expr.X)

	case *ast.SelectorExpr:
		if ident, ok := expr.X.(*ast.Ident); ok {
			return ident.Name + "." + expr.Sel.Name
		}

		return expr.Sel.Name

	default:
		return ""
	}
}
