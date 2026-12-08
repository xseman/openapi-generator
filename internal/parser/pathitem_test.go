package parser

import (
	"strings"
	"testing"

	"github.com/xseman/openapi-generator/internal/codegen"
)

// TestPathItemParameters guards the parameters a path item declares for all
// its operations: each joins the list of its own location, inline or by $ref,
// an operation's parameter of the same location and name replaces it, and a
// Swagger 2.0 $ref on the path item resolves. They used to land among the path
// parameters whatever their location (#23), and the 2.0 $ref stayed
// unresolved (#24).
func TestPathItemParameters(t *testing.T) {
	tests := []struct {
		name string
		spec string
		want string
	}{
		{
			name: "openapi 3",
			spec: `openapi: 3.0.3
info: {title: t, version: "1"}
paths:
  /items/{id}:
    parameters:
      - {name: id, in: path, required: true, schema: {type: string}}
      - $ref: "#/components/parameters/pretty"
      - {name: limit, in: query, schema: {type: string}}
      - {name: X-Trace, in: header, schema: {type: string}}
      - {name: session, in: cookie, schema: {type: string}}
    get:
      operationId: getItem
      parameters:
        - {name: limit, in: query, schema: {type: integer}}
        - {name: session, in: cookie, schema: {type: integer}}
      responses: {"204": {description: ok}}
components:
  parameters:
    pretty: {name: pretty, in: query, schema: {type: boolean}}
`,
			want: "path=id:string query=pretty:boolean,limit:number header=X-Trace:string cookie=session:number",
		},
		{
			name: "swagger 2.0",
			spec: `swagger: "2.0"
info: {title: t, version: "1"}
paths:
  /items/{id}:
    parameters:
      - {name: id, in: path, required: true, type: string}
      - $ref: "#/parameters/pretty"
      - {name: limit, in: query, type: string}
      - {name: X-Trace, in: header, type: string}
    get:
      operationId: getItem
      parameters:
        - {name: limit, in: query, type: integer}
      responses: {"204": {description: ok}}
parameters:
  pretty: {name: pretty, in: query, type: boolean}
`,
			want: "path=id:string query=pretty:boolean,limit:number header=X-Trace:string cookie=",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewParser()
			if err := p.LoadFromData([]byte(tt.spec)); err != nil {
				t.Fatal(err)
			}

			ops, err := p.GetOperations()
			if err != nil {
				t.Fatal(err)
			}

			op := ops["default"][0]
			got := strings.Join([]string{
				"path=" + paramTypes(op.PathParams),
				"query=" + paramTypes(op.QueryParams),
				"header=" + paramTypes(op.HeaderParams),
				"cookie=" + paramTypes(op.CookieParams),
			}, " ")

			if got != tt.want {
				t.Errorf("params = %s\nwant     %s", got, tt.want)
			}
		})
	}
}

// paramTypes lists params as name:type, comma separated.
func paramTypes(params []*codegen.CodegenParameter) string {
	names := make([]string, 0, len(params))
	for _, param := range params {
		names = append(names, param.BaseName+":"+param.DataType)
	}

	return strings.Join(names, ",")
}

// TestPathItemParameterSchemaUsed counts a schema that only a path item
// parameter refers to as used, so validate does not report it unused.
func TestPathItemParameterSchemaUsed(t *testing.T) {
	p := NewParser()
	if err := p.LoadFromData([]byte(`openapi: 3.0.3
info: {title: t, version: "1"}
paths:
  /items:
    parameters:
      - {name: color, in: query, schema: {$ref: "#/components/schemas/Color"}}
    get:
      operationId: listItems
      responses: {"204": {description: ok}}
components:
  schemas:
    Color: {type: string, enum: [red, blue]}
`)); err != nil {
		t.Fatal(err)
	}

	for _, warning := range p.ValidationWarnings {
		if strings.Contains(warning, "Color") {
			t.Errorf("warning %q, want none for Color", warning)
		}
	}
}
