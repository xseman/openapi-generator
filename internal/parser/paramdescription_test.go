package parser

import "testing"

// TestBodyAndFormParamUnescapedDescription checks that a request body and a
// form field carry their description as unescapedDescription too, which the
// typescript-fetch request interface prints: without it the JSDoc is empty.
func TestBodyAndFormParamUnescapedDescription(t *testing.T) {
	spec := []byte(`
openapi: 3.0.0
info:
  title: Parameter descriptions
  version: 1.0.0
paths:
  /pets:
    post:
      operationId: addPet
      requestBody:
        description: The pet to add
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/Pet'
      responses:
        '204':
          description: ok
  /pets/form:
    post:
      operationId: addPetForm
      requestBody:
        content:
          application/x-www-form-urlencoded:
            schema:
              type: object
              properties:
                name:
                  type: string
                  description: The pet's name
      responses:
        '204':
          description: ok
components:
  schemas:
    Pet:
      type: object
      properties:
        name:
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

	got := map[string]string{}

	for _, list := range ops {
		for _, op := range list {
			for _, param := range op.AllParams {
				got[param.BaseName] = param.UnescapedDescription
			}
		}
	}

	want := map[string]string{"Pet": "The pet to add", "name": "The pet's name"}
	for name, description := range want {
		if got[name] != description {
			t.Errorf("%s.UnescapedDescription = %q, want %q", name, got[name], description)
		}
	}
}
