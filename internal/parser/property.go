package parser

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/xseman/openapi-generator/internal/codegen"
)

// extractProperties extracts properties from an object schema.
func (p *Parser) extractProperties(schema *openapi3.Schema, _ *codegen.CodegenModel) []*codegen.CodegenProperty {
	if schema.Properties == nil {
		return nil
	}

	requiredSet := make(map[string]bool)
	for _, r := range schema.Required {
		requiredSet[r] = true
	}

	var props []*codegen.CodegenProperty

	for _, name := range p.orderedPropertyNames(schema) {
		propRef := schema.Properties[name]
		if propRef == nil || propRef.Value == nil {
			continue
		}

		required := requiredSet[name]
		prop := p.schemaRefToProperty(name, propRef, required)
		props = append(props, prop)
	}

	return props
}

// schemaRefToProperty builds a CodegenProperty from a property's SchemaRef,
// resolving a direct $ref to a named object schema into that model's type.
// schemaToProperty only receives the dereferenced *openapi3.Schema, so it cannot
// see the $ref; without this a property like {"$ref": "#/.../Zamestnanec"} would
// collapse to `any` via the "object" branch instead of typing as `Zamestnanec`.
func (p *Parser) schemaRefToProperty(name string, ref *openapi3.SchemaRef, required bool) *codegen.CodegenProperty {
	if ref == nil || ref.Value == nil {
		prop := &codegen.CodegenProperty{
			Name:             p.toVarName(name),
			BaseName:         name,
			Required:         required,
			DataType:         "any",
			Datatype:         "any",
			BaseType:         "any",
			DatatypeWithEnum: "any",
			IsPrimitiveType:  true,
			IsAnyType:        true,
		}

		return prop
	}

	prop := p.schemaToProperty(name, ref.Value, required)
	if ref.Ref == "" {
		p.inlineVars(prop, ref.Value)
		p.inlineMembers(prop, ref.Value)
	}

	// A $ref sets them; an `allOf: [$ref]` wrapper has them from its member.
	if ref.Ref != "" {
		prop.Ref = ref.Ref
		prop.IsEnumRef = prop.IsEnum
	}

	// Only object-like targets need the override: arrays, enums and primitives are
	// already typed correctly by schemaToProperty, and clobbering them with the
	// model name would be wrong.
	if ref.Ref != "" && (isObjectSchema(ref.Value) || len(ref.Value.Properties) > 0) {
		modelName := p.toModelName(extractRefName(ref.Ref))
		if modelName != "" && !isPrimitiveType(modelName) {
			prop.DataType = modelName
			prop.Datatype = modelName
			prop.BaseType = modelName
			prop.ComplexType = modelName
			prop.DatatypeWithEnum = modelName
			prop.IsModel = true
			prop.IsPrimitiveType = false
			prop.IsFreeFormObject = false
			prop.IsAnyType = false
		}
	}

	return prop
}

// inlineVars gives a property typed from an inline object schema, one with
// properties and no $ref, those properties as Vars, for a generator that
// declares a type for it. The TypeScript generators type it any and read none.
// An object that also takes additionalProperties gets none: a type of its
// properties alone would drop the other keys.
func (p *Parser) inlineVars(prop *codegen.CodegenProperty, schema *openapi3.Schema) {
	extra := schema.AdditionalProperties.Schema != nil ||
		(schema.AdditionalProperties.Has != nil && *schema.AdditionalProperties.Has)

	if !isObjectSchema(schema) || len(schema.Properties) == 0 || extra ||
		len(schema.AllOf) > 0 || len(schema.OneOf) > 0 || len(schema.AnyOf) > 0 {
		return
	}

	for _, name := range p.orderedPropertyNames(schema) {
		prop.Vars = append(prop.Vars, p.schemaRefToProperty(name, schema.Properties[name], slices.Contains(schema.Required, name)))
	}
}

// inlineMembers gives a property typed from an inline oneOf/anyOf of two or
// more members those members as ComposedSchemas, for a generator that
// declares a type for it. The TypeScript generators read the union from
// DataType instead.
func (p *Parser) inlineMembers(prop *codegen.CodegenProperty, schema *openapi3.Schema) {
	if len(schema.OneOf)+len(schema.AnyOf) < 2 || len(schema.AllOf) > 0 || len(schema.Properties) > 0 {
		return
	}

	members := func(refs openapi3.SchemaRefs) []*codegen.CodegenProperty {
		var out []*codegen.CodegenProperty
		for _, ref := range refs {
			out = append(out, p.schemaRefToProperty(prop.BaseName, ref, true))
		}

		return out
	}

	prop.ComposedSchemas = &codegen.CodegenComposedSchemas{OneOf: members(schema.OneOf), AnyOf: members(schema.AnyOf)}
}

// applyMemberType resolves a single composition member ($ref or inline schema)
// onto prop, copying its type-bearing fields. Returns false if the member could
// not be resolved to a concrete (non-any) type, leaving prop untouched.
func (p *Parser) applyMemberType(prop *codegen.CodegenProperty, ref *openapi3.SchemaRef) bool {
	member := p.schemaRefToProperty(prop.BaseName, ref, prop.Required)
	if member == nil || member.DataType == "" || member.DataType == "any" {
		return false
	}

	prop.DataType = member.DataType
	prop.BaseType = member.BaseType
	prop.ComplexType = member.ComplexType
	prop.DatatypeWithEnum = member.DatatypeWithEnum
	prop.IsModel = member.IsModel
	prop.IsArray = member.IsArray
	prop.IsMap = member.IsMap
	prop.IsContainer = member.IsContainer
	prop.IsEnum = member.IsEnum
	prop.IsPrimitiveType = member.IsPrimitiveType
	prop.IsFreeFormObject = member.IsFreeFormObject
	prop.Items = member.Items
	prop.AllowableValues = member.AllowableValues
	prop.EnumName = member.EnumName
	prop.Ref = member.Ref
	prop.IsEnumRef = member.IsEnumRef

	// A wrapper of an enum model (`allOf: [$ref]`, a nullable 3.1 $ref) is
	// typed as that model, as upstream types it, not as a copy of its values.
	if member.IsEnumRef {
		name := p.toModelName(extractRefName(member.Ref))
		prop.DataType, prop.BaseType, prop.ComplexType, prop.DatatypeWithEnum = name, name, name, name
		prop.IsEnum, prop.IsModel, prop.IsPrimitiveType = false, true, false
	}

	return true
}

// applyComposition types prop as the member, or the union or intersection
// of the members, its allOf, oneOf or anyOf names; false when it has none.
func (p *Parser) applyComposition(prop *codegen.CodegenProperty, schema *openapi3.Schema) bool {
	switch {
	case len(schema.AllOf) == 1:
		return p.applyMemberType(prop, schema.AllOf[0])
	case len(schema.AllOf) > 1:
		return p.applyCompositeType(prop, schema.AllOf, " & ")
	case len(schema.OneOf) == 1:
		return p.applyMemberType(prop, schema.OneOf[0])
	case len(schema.OneOf) > 1:
		return p.applyCompositeType(prop, schema.OneOf, " | ")
	case len(schema.AnyOf) == 1:
		return p.applyMemberType(prop, schema.AnyOf[0])
	case len(schema.AnyOf) > 1:
		return p.applyCompositeType(prop, schema.AnyOf, " | ")
	}

	return false
}

// applyCompositeType builds a union ("|") or intersection ("&") type from the
// composition members and registers the member models for import. No single
// (de)serializer exists for a union/intersection, so the value is passed through.
func (p *Parser) applyCompositeType(prop *codegen.CodegenProperty, refs openapi3.SchemaRefs, sep string) bool {
	names, models := p.memberTypeNames(refs)
	if len(names) == 0 {
		return false
	}

	joined := strings.Join(names, sep)
	prop.DataType = joined
	prop.BaseType = joined
	prop.DatatypeWithEnum = joined
	prop.IsPrimitiveType = false
	prop.IsFreeFormObject = true
	prop.ComposedModels = models

	return true
}

// memberTypeNames resolves composition members to their TypeScript type strings,
// using the referenced model for $ref members and the recursively resolved type
// for inline members. Empty/any members are dropped and duplicates removed.
// The second return value lists the bare importable model names the members
// reference (e.g. Foo for an Array<Foo> member), for import generation.
func (p *Parser) memberTypeNames(refs openapi3.SchemaRefs) ([]string, []string) {
	names := make([]string, 0, len(refs))
	models := make([]string, 0, len(refs))
	seen := make(map[string]bool)
	seenModels := make(map[string]bool)

	for _, m := range refs {
		if m == nil {
			continue
		}

		var t, imp string

		switch {
		case m.Ref != "":
			t = p.toModelName(extractRefName(m.Ref))
			imp = t

		case m.Value != nil:
			mp := p.schemaToProperty("member", m.Value, false)

			t = mp.DataType
			switch {
			case mp.ComplexType != "":
				imp = mp.ComplexType
			case mp.IsModel:
				imp = t
			}
		}

		// A member typed any that says something (an inline object, not {})
		// makes the union any: without it, string | object reads as string.
		if t == "any" && m.Value != nil && !m.Value.IsEmpty() {
			return []string{"any"}, models
		}

		if t == "" || t == "any" || seen[t] {
			continue
		}

		seen[t] = true
		names = append(names, t)

		if imp != "" && !isPrimitiveType(imp) && !seenModels[imp] {
			seenModels[imp] = true
			models = append(models, imp)
		}
	}

	return names, models
}

// schemaToProperty converts an OpenAPI schema to a CodegenProperty.
func (p *Parser) schemaToProperty(name string, schema *openapi3.Schema, required bool) *codegen.CodegenProperty {
	prop := &codegen.CodegenProperty{
		Name:                 p.toVarName(name),
		BaseName:             name,
		Required:             required,
		Deprecated:           schema.Deprecated,
		IsReadOnly:           schema.ReadOnly,
		IsWriteOnly:          schema.WriteOnly,
		IsNullable:           schema.Nullable,
		Description:          escapeUnsafeChars(schema.Description),
		UnescapedDescription: escapeUnsafeChars(schema.Description),
		Title:                schema.Title,
		Example:              fmt.Sprintf("%v", schema.Example),
		VendorExtensions:     convertExtensions(schema.Extensions),
	}

	// Set name variants
	prop.NameInLowerCase = strings.ToLower(prop.Name)
	prop.NameInCamelCase = p.toVarName(name)
	prop.NameInPascalCase = p.toModelName(name)
	prop.NameInSnakeCase = toSnakeCase(name)
	prop.HasSanitizedName = prop.Name != name

	// Getters/setters
	prop.Getter = "get" + p.toModelName(name)
	prop.Setter = "set" + p.toModelName(name)

	// Get schema type
	schemaType := ""
	if schema.Type != nil && len(schema.Type.Slice()) > 0 {
		schemaType = schema.Type.Slice()[0]
	}

	prop.OpenApiType = schemaType

	// Handle enums
	if len(schema.Enum) > 0 {
		prop.IsEnum = true
		prop.IsInnerEnum = true
		vars := enumVars(schema.Enum, enumIsString(schema))
		prop.AllowableValues = map[string]any{
			"values":   schema.Enum,
			"enumVars": vars,
		}
		// A lone value is checked in the model's type guard, which tells oneOf
		// members apart by such a tag (`kind: {enum: [known]}`). A list, as the
		// template's mustache has no -first/-last to spot it.
		if len(vars) == 1 {
			prop.AllowableValues["singleValue"] = []map[string]any{{"value": vars[0]["value"], "isString": vars[0]["isString"]}}
		}

		prop.EnumName = p.toEnumName(name)
		prop.DatatypeWithEnum = prop.EnumName
	}

	// A string barred from some values (not: {enum: [...]}) is checked in the
	// model's type guard, so a oneOf can tell it from the member that takes them.
	if cmp := notEnumComparison(prop, schema, schemaType); cmp != "" {
		prop.VendorExtensions = maps.Clone(prop.VendorExtensions)
		prop.VendorExtensions["x-typescript-fetch-not-enum-comparison"] = cmp
	}

	// Type-specific handling
	switch schemaType {
	case "array":
		prop.IsArray = true
		prop.IsContainer = true
		prop.ContainerType = "array"

		switch {
		case schema.Items != nil && schema.Items.Ref != "":
			modelName := p.toModelName(extractRefName(schema.Items.Ref))
			prop.Items = &codegen.CodegenProperty{
				DataType:   modelName,
				Datatype:   modelName,
				IsModel:    true,
				IsNullable: schema.Items.Value != nil && schema.Items.Value.Nullable && !schema.Items.Value.Type.Is(openapi3.TypeArray),
			}
			prop.DataType = "Array<" + itemType(prop.Items, modelName) + ">"
			prop.Datatype = prop.DataType
			prop.BaseType = modelName
			prop.ComplexType = modelName

		case schema.Items != nil && schema.Items.Value != nil:
			prop.Items = p.schemaToProperty(name+"Item", schema.Items.Value, false)
			p.inlineVars(prop.Items, schema.Items.Value)
			p.inlineMembers(prop.Items, schema.Items.Value)
			prop.DataType = "Array<" + itemType(prop.Items, prop.Items.DataType) + ">"
			prop.Datatype = prop.DataType

			prop.BaseType = prop.Items.DataType
			if prop.Items.IsModel {
				prop.ComplexType = prop.Items.DataType
			}

			// Composite (union) items have no per-element (de)serializer: treat
			// them as primitive so elements pass through instead of referencing
			// an undefined <union>FromJSON helper.
			if prop.Items.IsFreeFormObject && !prop.Items.IsPrimitiveType {
				prop.Items.IsPrimitiveType = true
			}

		default:
			prop.DataType = "Array<any>"
			prop.Datatype = "Array<any>"
			prop.BaseType = "any"
		}

		prop.UniqueItems = schema.UniqueItems

		// When the array items are an enum, surface the enum on the array itself so a named
		// enum is generated and the element type references it. DataType stays the underlying
		// "Array<...>" while DatatypeWithEnum carries the enum element type, mirroring the
		// scalar-enum convention.
		if prop.Items != nil && prop.Items.IsEnum {
			prop.IsEnum = true
			prop.EnumName = p.toEnumName(name)
			prop.AllowableValues = prop.Items.AllowableValues
			prop.DatatypeWithEnum = "Array<" + itemType(prop.Items, prop.EnumName) + ">"
		}

	case "object":
		switch {
		case len(schema.Properties) == 0 && len(schema.AllOf) > 1 && p.applyComposition(prop, schema):
			// type: object over an allOf of models is their intersection.
		case len(schema.Properties) > 0:
			// For inline objects with properties, we don't generate a model
			// so treat them as "any" for simplicity
			prop.DataType = "any"
			prop.BaseType = "any"
			prop.IsPrimitiveType = true
			prop.IsFreeFormObject = true

		case schema.AdditionalProperties.Schema != nil:
			// Typed map: `additionalProperties` is a schema (possibly a $ref),
			// e.g. {[key: string]: boolean} or {[key: string]: SomeModel}.
			prop.IsMap = true
			prop.IsContainer = true
			prop.ContainerType = "map"
			prop.Items = p.schemaRefToProperty("value", schema.AdditionalProperties.Schema, false)
			prop.DataType = "{ [key: string]: " + itemType(prop.Items, prop.Items.DataType) + "; }"
			prop.BaseType = prop.Items.DataType

			prop.IsPrimitiveType = prop.Items.IsPrimitiveType
			if prop.Items.IsModel {
				prop.ComplexType = prop.Items.BaseType
			}

		case schema.AdditionalProperties.Has != nil && *schema.AdditionalProperties.Has:
			// Free-form map: `additionalProperties: true`.
			prop.IsMap = true
			prop.IsContainer = true
			prop.ContainerType = "map"
			prop.DataType = "{ [key: string]: any; }"
			prop.BaseType = "any"
			prop.IsPrimitiveType = true
			prop.IsFreeFormObject = true

		default:
			prop.IsFreeFormObject = true
			prop.DataType = "any"
			prop.IsPrimitiveType = true
		}

	case "string":
		prop.IsString = true
		prop.IsPrimitiveType = true

		switch schema.Format {
		case "date":
			prop.IsDate = true
			prop.DataType = p.getSchemaType("string", "date")

		case "date-time":
			prop.IsDateTime = true
			prop.DataType = p.getSchemaType("string", "date-time")

		case "uuid":
			prop.IsUuid = true
			prop.DataType = "string"

		case "uri":
			prop.IsUri = true
			prop.DataType = "string"

		case "email":
			prop.IsEmail = true
			prop.DataType = "string"

		case "password":
			prop.IsPassword = true
			prop.DataType = "string"

		case "binary":
			prop.IsBinary = true
			prop.IsFile = true
			prop.DataType = "Blob"
			prop.IsPrimitiveType = false

		case "byte":
			prop.IsByteArray = true
			prop.DataType = "string"

		default:
			prop.DataType = "string"
		}

	case "integer":
		prop.IsInteger = true
		prop.IsNumeric = true

		prop.IsPrimitiveType = true
		if schema.Format == "int64" {
			prop.IsLong = true
		}

		prop.DataType = "number"

	case "number":
		prop.IsNumber = true
		prop.IsNumeric = true
		prop.IsPrimitiveType = true

		switch schema.Format {
		case "float":
			prop.IsFloat = true
		case "double":
			prop.IsDouble = true
		}

		prop.DataType = "number"

	case "boolean":
		prop.IsBoolean = true
		prop.IsPrimitiveType = true
		prop.DataType = "boolean"

	default:
		// No explicit "type": resolve composition (allOf/oneOf/anyOf) to the
		// member type(s) that are available instead of collapsing to `any`.
		if resolved := p.applyComposition(prop, schema); !resolved {
			prop.DataType = p.getSchemaType(schemaType, schema.Format)
			if prop.DataType != "any" && prop.DataType != "" {
				prop.IsModel = true
			}
		}
	}

	// Handle $ref - this would need to look at the schema reference
	if prop.DataType == "" {
		prop.DataType = "any"
		prop.IsAnyType = true
	}

	// Sync Datatype with DataType for template compatibility
	prop.Datatype = prop.DataType

	// Also sync Items.Datatype if present
	if prop.Items != nil && prop.Items.Datatype == "" {
		prop.Items.Datatype = prop.Items.DataType
	}

	// Set DatatypeWithEnum if not already set
	if prop.DatatypeWithEnum == "" {
		prop.DatatypeWithEnum = prop.DataType
	}

	// Validation
	prop.Pattern = schema.Pattern
	prop.Minimum, prop.ExclusiveMinimum = bound(schema.Min, schema.ExclusiveMin)
	prop.Maximum, prop.ExclusiveMaximum = bound(schema.Max, schema.ExclusiveMax)

	prop.MinLength = intPtr(int(schema.MinLength))
	prop.MaxLength = uint64ToIntPtr(schema.MaxLength)
	prop.MinItems = intPtr(int(schema.MinItems))
	prop.MaxItems = uint64ToIntPtr(schema.MaxItems)
	prop.HasValidation = prop.Pattern != "" || prop.Minimum != "" || prop.Maximum != "" ||
		prop.MinLength != nil || prop.MaxLength != nil ||
		prop.MinItems != nil || prop.MaxItems != nil

	// Default value
	if schema.Default != nil {
		prop.DefaultValue = fmt.Sprintf("%v", schema.Default)
	}

	// Set lowercase datatype alias for templates
	prop.Datatype = prop.DataType

	// IsDateType/IsDateTimeType mark a date typed as a JS Date. The typescript-fetch
	// templates key date (de)serialization (parseDate / serializeDate) off them, so a
	// date mapped to string (withoutRuntimeChecks) passes through untouched, as upstream.
	prop.IsDateType = prop.IsDate && prop.DataType == "Date"
	prop.IsDateTimeType = prop.IsDateTime && prop.DataType == "Date"

	return prop
}

// isObjectSchema reports whether the schema's primary type is "object".
func isObjectSchema(schema *openapi3.Schema) bool {
	return schema.Type != nil && len(schema.Type.Slice()) > 0 && schema.Type.Slice()[0] == "object"
}

// enumVars builds the allowableValues.enumVars the enum templates iterate.
// isString records whether each value must be quoted as a string literal. It is
// stored on the enumVar itself rather than relying on Mustache context fallback
// to the enclosing property: an array-of-enum parameter is not itself a string,
// so the values of its inherited enumVars would otherwise render unquoted.
func enumVars(values []any, isString bool) []map[string]any {
	vars := make([]map[string]any, 0, len(values))
	seen := make(map[string]int)
	quote := strings.NewReplacer(`\`, `\\`, "'", `\'`, "\n", `\n`, "\r", `\r`, "\u2028", `\u2028`, "\u2029", `\u2029`) // for a single-quoted string literal

	for _, v := range values {
		// null is no member: a nullable enum lists it, the property carries it.
		if v == nil {
			continue
		}

		// Values that name alike (low, LOW) get a count suffix (Low, Low2), as upstream.
		valueStr := fmt.Sprintf("%v", v)
		name := toEnumVarName(valueStr)

		seen[name]++
		if seen[name] > 1 {
			name += strconv.Itoa(seen[name])
		}

		vars = append(vars, map[string]any{
			"name":     name,
			"value":    quote.Replace(valueStr),
			"isString": isString,
		})
	}

	return vars
}

// notEnumComparison is the TypeScript condition that holds when a value carries
// one of the values a string property's `not: {enum: [...]}` excludes, under
// both its sanitized and wire names; "" when there is nothing to compare.
// Non-string excluded values are skipped: the property is a string.
func notEnumComparison(prop *codegen.CodegenProperty, schema *openapi3.Schema, schemaType string) string {
	if schemaType != "string" || schema.Not == nil || schema.Not.Value == nil {
		return ""
	}

	names := []string{prop.Name}
	if prop.HasSanitizedName {
		names = append(names, prop.BaseName)
	}

	var comparisons []string

	for _, v := range schema.Not.Value.Enum {
		var literal string

		switch v := v.(type) {
		case nil:
			literal = "null"
		case string:
			literal = strconv.Quote(v)
		default:
			continue
		}

		for _, n := range names {
			comparisons = append(comparisons, "(value as Record<string, unknown>)["+strconv.Quote(n)+"] === "+literal)
		}
	}

	return strings.Join(comparisons, " || ")
}

// enumIsString reports whether an enum's values are string literals: all but a
// number or boolean enum's, and an untyped enum's unless all are numbers, as upstream.
func enumIsString(schema *openapi3.Schema) bool {
	if schema.Type == nil || len(schema.Type.Slice()) == 0 {
		return slices.ContainsFunc(schema.Enum, func(v any) bool {
			_, isNumber := v.(float64)

			return v != nil && !isNumber
		})
	}

	return !schema.Type.Is("integer") && !schema.Type.Is("number") && !schema.Type.Is("boolean")
}

// itemType is t, the type of an array item or a map value, with null added
// when the item is nullable: a nullable model in a list is Array<Book | null>.
func itemType(item *codegen.CodegenProperty, t string) string {
	if item.IsNullable {
		return t + " | null"
	}

	return t
}
