package model

type Endpoint struct {
	Method      string `json:"method"`
	Path        string `json:"path"`
	Handler     string `json:"handler"`
	HandlerFile string `json:"handler_file"`

	Description string `json:"description"`

	Request   *Schema    `json:"request,omitempty"`
	Responses []Response `json:"responses"`
}

type Schema struct {
	Name       string     `json:"name"`
	Type       string     `json:"type"`
	Properties []Property `json:"properties"`
}

type Property struct {
	Name     string  `json:"name"`
	Type     string  `json:"type"`
	Required bool    `json:"required"`
	Schema   *Schema `json:"schema,omitempty"`
}

type Response struct {
	StatusCode  int     `json:"status_code"`
	Description string  `json:"description"`
	Schema      *Schema `json:"schema,omitempty"`
}
