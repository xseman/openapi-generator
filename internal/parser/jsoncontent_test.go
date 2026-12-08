package parser

import "testing"

// TestJSONContentParams checks that a query or header parameter typed
// through a JSON content entry gets that entry's type and is marked to go out
// as JSON, a vendor +json one too, while text content and a schema are not.
func TestJSONContentParams(t *testing.T) {
	spec := []byte(`
openapi: 3.0.0
info:
  title: JSON content parameters
  version: 1.0.0
paths:
  /json:
    get:
      operationId: getJson
      parameters:
        - name: X-Json-Arg
          in: header
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Arg'
        - name: X-Vendor-Arg
          in: header
          content:
            application/vnd.example+json; charset=utf-8:
              schema:
                $ref: '#/components/schemas/Arg'
        - name: X-Text-Arg
          in: header
          content:
            text/plain:
              schema:
                $ref: '#/components/schemas/Arg'
        - name: X-Plain-Arg
          in: header
          schema:
            type: string
        - name: filter
          in: query
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Arg'
        - name: ids
          in: query
          content:
            application/json:
              schema:
                type: array
                items:
                  type: integer
        - name: plain
          in: query
          schema:
            type: string
      responses:
        '204':
          description: ok
components:
  schemas:
    Arg:
      type: object
      properties:
        id:
          type: string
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

	wantJSON := map[string]bool{
		"X-Json-Arg":   true,
		"X-Vendor-Arg": true,
		"X-Text-Arg":   false,
		"X-Plain-Arg":  false,
		"filter":       true,
		"ids":          true,
		"plain":        false,
	}
	wantType := map[string]string{"X-Json-Arg": "Arg", "X-Vendor-Arg": "Arg", "X-Text-Arg": "Arg", "filter": "Arg", "ids": "Array<number>"}

	for _, list := range ops {
		for _, op := range list {
			for _, param := range op.AllParams {
				if got := param.QueryIsJsonMimeType || param.HeaderIsJsonMimeType; got != wantJSON[param.BaseName] {
					t.Errorf("%s: JSON content = %v, want %v", param.BaseName, got, wantJSON[param.BaseName])
				}

				if want, ok := wantType[param.BaseName]; ok && param.DataType != want {
					t.Errorf("%s.DataType = %q, want %q", param.BaseName, param.DataType, want)
				}
			}
		}
	}
}
