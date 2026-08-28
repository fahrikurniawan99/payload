package analyzer

import (
	"go/ast"

	"github.com/fahrikurniawan99/payload/internal/model"
)

func AnalyzeRequestSchema(
	fn *ast.FuncDecl,
	file *ast.File,
) *model.Schema {
	request := AnalyzeRequest(fn)

	if request == nil {
		return nil
	}

	structType := FindStruct(file, request.Type)

	if structType == nil {
		return nil
	}

	fields := ParseStructFields(structType)

	return BuildSchema(request.Type, fields)
}
