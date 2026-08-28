package analyzer

import (
	"github.com/fahrikurniawan99/payload/internal/model"
)

func BuildRecursiveSchema(
	project *Project,
	name string,
	fields []FieldInfo,
) *model.Schema {
	schema := &model.Schema{
		Name: name,
		Type: "object",
	}

	for _, field := range fields {
		if field.JSONName == "" {
			continue
		}

		property := model.Property{
			Name:     field.JSONName,
			Type:     field.Type,
			Required: field.Required,
		}

		typeInfo := AnalyzeType(field.Expr)

		if typeInfo == nil {
			schema.Properties = append(
				schema.Properties,
				property,
			)
			continue
		}

		switch typeInfo.Kind {
		case "array":
			if typeInfo.Element != nil &&
				typeInfo.Element.Kind == "named" {

				nested := project.ResolveStruct(
					typeInfo.Element.Name,
				)

				if nested != nil {
					nestedFields := ParseStructFields(
						nested.Decl,
					)

					property.Type = "array"
					property.Schema = BuildRecursiveSchema(
						project,
						typeInfo.Element.Name,
						nestedFields,
					)
				}
			}

		case "named":
			nested := project.ResolveStruct(
				typeInfo.Name,
			)

			if nested != nil {
				nestedFields := ParseStructFields(
					nested.Decl,
				)

				property.Type = "object"
				property.Schema = BuildRecursiveSchema(
					project,
					typeInfo.Name,
					nestedFields,
				)
			}
		}

		schema.Properties = append(
			schema.Properties,
			property,
		)
	}

	return schema
}
