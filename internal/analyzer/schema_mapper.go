package analyzer

import "github.com/fahrikurniawan99/payload/internal/model"

func BuildSchema(name string, fields []FieldInfo) *model.Schema {
	schema := &model.Schema{
		Name: name,
		Type: "object",
	}

	for _, field := range fields {
		if field.JSONName == "" {
			continue
		}

		schema.Properties = append(schema.Properties, model.Property{
			Name:     field.JSONName,
			Type:     field.Type,
			Required: field.Required,
		})
	}

	return schema
}
