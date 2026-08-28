package analyzer

import (
	"go/ast"

	"github.com/fahrikurniawan99/payload/internal/model"
)

func AnalyzeResponseSchemas(
	project *Project,
	fn *ast.FuncDecl,
) []model.Response {
	responses := FindResponses(fn)

	if len(responses) == 0 {
		return nil
	}

	result := make([]model.Response, 0, len(responses))

	for _, response := range responses {
		item := model.Response{
			StatusCode:  response.StatusCode,
			Description: StatusDescription(response.StatusCode),
		}

		if response.Type == "" {
			result = append(result, item)
			continue
		}

		structInfo := project.ResolveStruct(response.Type)

		if structInfo != nil {
			fields := ParseStructFields(structInfo.Decl)

			item.Schema = BuildRecursiveSchema(
				project,
				response.Type,
				fields,
			)
		}

		result = append(result, item)
	}

	return result
}
