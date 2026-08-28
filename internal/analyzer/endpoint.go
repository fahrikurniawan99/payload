package analyzer

import (
	"github.com/fahrikurniawan99/payload/internal/model"
)

func AnalyzeEndpoint(
	project *Project,
	endpoint model.Endpoint,
) model.Endpoint {
	function, ok := project.Functions[endpoint.Handler]
	if !ok {
		return endpoint
	}

	endpoint.Parameters = FindPathParameters(endpoint.Path)

	queryParameters := FindQueryParameters(function.Decl)

	endpoint.Parameters = append(
		endpoint.Parameters,
		queryParameters...,
	)

	headerParameters := FindHeaderParameters(function.Decl)

	endpoint.Parameters = append(
		endpoint.Parameters,
		headerParameters...,
	)

	// Request
	request := AnalyzeRequest(function.Decl)

	if request != nil {
		structInfo := project.ResolveStruct(request.Type)

		if structInfo != nil {
			fields := ParseStructFields(structInfo.Decl)

			endpoint.Request = BuildRecursiveSchema(
				project,
				request.Type,
				fields,
			)
		}
	}

	// Responses
	endpoint.Responses = AnalyzeResponseSchemas(
		project,
		function.Decl,
	)

	return endpoint
}
