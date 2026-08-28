package analyzer

import (
	"strings"

	"github.com/fahrikurniawan99/payload/internal/model"
)

func FindPathParameters(path string) []model.Parameter {
	parts := strings.Split(path, "/")

	var parameters []model.Parameter

	for _, part := range parts {
		if !strings.HasPrefix(part, ":") {
			continue
		}

		name := strings.TrimPrefix(part, ":")

		if name == "" {
			continue
		}

		parameters = append(parameters, model.Parameter{
			Name:     name,
			In:       "path",
			Type:     "string",
			Required: true,
		})
	}

	return parameters
}
