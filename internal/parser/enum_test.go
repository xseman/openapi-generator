package parser

import "testing"

// TestModelEnumHasEnumVars guards against top-level enum schemas rendering as an
// empty `export const Status = {} as const`: the enum templates iterate
// allowableValues.enumVars, which only inline (property) enums used to get.
func TestModelEnumHasEnumVars(t *testing.T) {
	spec := []byte(`
openapi: 3.0.0
info:
  title: Enums
  version: 1.0.0
paths: {}
components:
  schemas:
    Status:
      type: string
      nullable: true
      enum: [active, "weird value!", ACTIVE, null]
    Priority:
      type: integer
      enum: [0, 99, -1]
    Untyped:
      enum: [placed, 'a\b', "two\nlines"]
    UntypedNumbers:
      enum: [1, 2]
`)

	p := NewParser()

	p.SkipValidation = true
	if err := p.LoadFromData(spec); err != nil {
		t.Fatalf("LoadFromData: %v", err)
	}

	models, err := p.GetModels()
	if err != nil {
		t.Fatalf("GetModels: %v", err)
	}

	for _, tt := range []struct {
		model    string
		want     []string
		isString bool
	}{
		{"Status", []string{"Active", "WeirdValue", "Active2"}, true},
		{"Priority", []string{"_0", "_99", "Minus1"}, false},
		{"Untyped", []string{"Placed", "AB", "TwoLines"}, true}, // no type: quoted, as upstream
		{"UntypedNumbers", []string{"_1", "_2"}, false},         // ...unless all are numbers
	} {
		vars, _ := findModel(t, models, tt.model).AllowableValues["enumVars"].([]map[string]any)
		if len(vars) != len(tt.want) {
			t.Fatalf("%s enumVars = %v, want names %v", tt.model, vars, tt.want)
		}

		if tt.model == "Untyped" && (vars[1]["value"] != `a\\b` || vars[2]["value"] != `two\nlines`) {
			t.Errorf("Untyped values = %v, %v, want the backslash and the line break escaped", vars[1]["value"], vars[2]["value"])
		}

		for i, v := range vars {
			if v["name"] != tt.want[i] || v["isString"] != tt.isString {
				t.Errorf("%s enumVars[%d] = %v, want name %s, isString %v", tt.model, i, v, tt.want[i], tt.isString)
			}
		}
	}
}

// TestEnumRefParams marks a parameter and a form field that refer to an enum
// model as an enum ref, through `allOf: [$ref]` too: without the mark
// typescript-fetch takes the wrapper for an object and sends no value.
func TestEnumRefParams(t *testing.T) {
	spec := []byte(`
openapi: 3.0.0
info:
  title: Enum ref parameters
  version: 1.0.0
paths:
  /items/{window}:
    post:
      operationId: listItems
      parameters:
        - name: window
          in: path
          required: true
          schema:
            $ref: '#/components/schemas/Window'
        - name: created
          in: query
          schema:
            allOf:
              - $ref: '#/components/schemas/Window'
            default: 6
      requestBody:
        content:
          application/x-www-form-urlencoded:
            schema:
              type: object
              properties:
                since:
                  allOf:
                    - $ref: '#/components/schemas/Window'
      responses:
        '204':
          description: ok
components:
  schemas:
    Window:
      type: integer
      enum: [1, 3, 6]
`)

	p := NewParser()

	p.SkipValidation = true
	if err := p.LoadFromData(spec); err != nil {
		t.Fatalf("LoadFromData: %v", err)
	}

	ops, err := p.GetOperations()
	if err != nil {
		t.Fatalf("GetOperations: %v", err)
	}

	op := ops["default"][0]
	if len(op.AllParams) != 3 {
		t.Fatalf("AllParams = %d, want 3", len(op.AllParams))
	}

	for _, param := range op.AllParams {
		if !param.IsEnumRef {
			t.Errorf("%s.IsEnumRef = false, want true", param.BaseName)
		}
	}
}
