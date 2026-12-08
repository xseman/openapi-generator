// Package template provides Mustache template rendering functionality.
package template

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/cbroglie/mustache"
)

// RenderFunc is the function signature for mustache rendering.
type RenderFunc = mustache.RenderFunc

// Engine handles Mustache template rendering.
type Engine struct {
	// TemplateDir is the directory containing templates
	TemplateDir string

	// Partials cache
	partials map[string]string

	// Custom lambdas for templates
	Lambdas map[string]func(text string, render mustache.RenderFunc) (string, error)

	// Verbose enables debug logging of template execution
	Verbose bool

	// fsys is the embedded filesystem (optional, for embedded templates)
	fsys fs.FS
}

// NewEngine creates a new template engine.
func NewEngine(templateDir string) *Engine {
	return &Engine{
		TemplateDir: templateDir,
		partials:    make(map[string]string),
		Lambdas:     make(map[string]func(text string, render mustache.RenderFunc) (string, error)),
	}
}

// LoadPartials loads all partial templates from the template directory.
func (e *Engine) LoadPartials() error {
	return filepath.WalkDir(e.TemplateDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() || !strings.HasSuffix(path, ".mustache") {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read partial %s: %w", path, err)
		}

		// Get relative name without extension
		relPath, _ := filepath.Rel(e.TemplateDir, path)
		name := strings.TrimSuffix(relPath, ".mustache")
		name = strings.ReplaceAll(name, string(filepath.Separator), "/")

		e.partials[name] = string(content)
		if e.Verbose {
			fmt.Printf("[TEMPLATE] Loaded partial: %s\n", name)
		}

		return nil
	})
}

// RegisterLambda registers a custom lambda function.
func (e *Engine) RegisterLambda(name string, fn func(text string, render mustache.RenderFunc) (string, error)) {
	e.Lambdas[name] = fn
}

// RegisterDefaultLambdas registers the default set of lambdas used by openapi-generator.
func (e *Engine) RegisterDefaultLambdas() {
	// lowercase lambda
	e.RegisterLambda("lowercase", func(text string, render mustache.RenderFunc) (string, error) {
		rendered, err := render(text)
		if err != nil {
			return "", err
		}

		return strings.ToLower(rendered), nil
	})

	// uppercase lambda
	e.RegisterLambda("uppercase", func(text string, render mustache.RenderFunc) (string, error) {
		rendered, err := render(text)
		if err != nil {
			return "", err
		}

		return strings.ToUpper(rendered), nil
	})

	// camelcase lambda
	e.RegisterLambda("camelcase", func(text string, render mustache.RenderFunc) (string, error) {
		rendered, err := render(text)
		if err != nil {
			return "", err
		}

		return toCamelCase(rendered), nil
	})

	// pascalcase lambda
	e.RegisterLambda("pascalcase", func(text string, render mustache.RenderFunc) (string, error) {
		rendered, err := render(text)
		if err != nil {
			return "", err
		}

		return toPascalCase(rendered), nil
	})

	// snakecase lambda
	e.RegisterLambda("snakecase", func(text string, render mustache.RenderFunc) (string, error) {
		rendered, err := render(text)
		if err != nil {
			return "", err
		}

		return toSnakeCase(rendered), nil
	})

	// kebabcase lowercases the text and joins its alphanumeric runs with "-",
	// so a spec title such as "Pets API" makes a valid npm name, pets-api.
	e.RegisterLambda("kebabcase", func(text string, render mustache.RenderFunc) (string, error) {
		rendered, err := render(text)
		if err != nil {
			return "", err
		}

		words := strings.FieldsFunc(strings.ToLower(rendered), func(r rune) bool {
			return !isAlphanumeric(r)
		})

		return strings.Join(words, "-"), nil
	})

	// indented_star_1 renders a JSDoc comment body indented by one space with a
	// "* " prefix. The first line is left as-is because callers emit the leading
	// " * " literally in the template; only continuation lines are prefixed here.
	e.RegisterLambda("indented_star_1", func(text string, render mustache.RenderFunc) (string, error) {
		rendered, err := render(text)
		if err != nil {
			return "", err
		}

		return indentWithPrefix(rendered, 1, " ", "* ", false), nil
	})

	// indented_star_4 renders a JSDoc comment body indented by five spaces with a
	// "* " prefix on every line (the caller emits no leading prefix of its own).
	e.RegisterLambda("indented_star_4", func(text string, render mustache.RenderFunc) (string, error) {
		rendered, err := render(text)
		if err != nil {
			return "", err
		}

		return indentWithPrefix(rendered, 5, " ", "* ", true), nil
	})

	// indented_1 - indents by 1 level (4 spaces)
	e.RegisterLambda("indented_1", func(text string, render mustache.RenderFunc) (string, error) {
		rendered, err := render(text)
		if err != nil {
			return "", err
		}

		return indent(rendered, "    "), nil
	})

	// indented_2 - indents by 2 levels (8 spaces)
	e.RegisterLambda("indented_2", func(text string, render mustache.RenderFunc) (string, error) {
		rendered, err := render(text)
		if err != nil {
			return "", err
		}

		return indent(rendered, "        "), nil
	})
}

// Render renders a template with the given data.
// If the engine was created with NewEngineFromFS, it reads from the embedded filesystem.
func (e *Engine) Render(templateName string, data any) (string, error) {
	if e.Verbose {
		fmt.Printf("[TEMPLATE] Rendering template: %s\n", templateName)
	}

	var (
		content []byte
		err     error
	)

	if e.fsys != nil {
		// Read from embedded filesystem. Paths in embed.FS must always use forward slashes
		// per the Go specification, so we intentionally construct the path with "/" rather
		// than using filepath.Join (which is OS-dependent).
		templatePath := e.TemplateDir + "/" + templateName

		content, err = fs.ReadFile(e.fsys, templatePath)
		if err != nil {
			return "", fmt.Errorf("failed to read embedded template %s: %w", templateName, err)
		}
	} else {
		// Read from filesystem
		templatePath := filepath.Join(e.TemplateDir, templateName)

		content, err = os.ReadFile(templatePath)
		if err != nil {
			return "", fmt.Errorf("failed to read template %s: %w", templateName, err)
		}
	}

	return e.RenderString(string(content), data)
}

// RenderString renders a template string with the given data.
func (e *Engine) RenderString(template string, data any) (string, error) {
	// Create partial provider
	provider := &partialProvider{partials: e.partials, Verbose: e.Verbose}

	// Merge data with lambdas
	mergedData := e.mergeDataWithLambdas(data)

	// Parse and render
	tmpl, err := mustache.ParseStringPartials(template, provider)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}

	result, err := tmpl.Render(mergedData)
	if err != nil {
		return "", fmt.Errorf("failed to render template: %w", err)
	}

	return result, nil
}

// RenderToFile renders a template and writes to a file.
func (e *Engine) RenderToFile(templateName string, data any, outputPath string) error {
	if e.Verbose {
		fmt.Printf("[TEMPLATE] Processing: %s -> %s\n", templateName, outputPath)
	}

	result, err := e.Render(templateName, data)
	if err != nil {
		return err
	}

	// Tidy whitespace artifacts left by Mustache section rendering so the
	// generated TypeScript sources are formatted consistently. Other outputs
	// (Dart, package.json, README, ...) are written verbatim.
	if strings.HasSuffix(outputPath, ".ts") {
		result = normalizeTypeScript(result)
	}

	// Go sources go through go/format. One that does not parse is still
	// written, unformatted, so the error can be read against the file.
	var formatErr error

	if strings.HasSuffix(outputPath, ".go") {
		if formatted, err := formatGo([]byte(result)); err != nil {
			formatErr = fmt.Errorf("failed to format %s: %w", outputPath, err)
		} else {
			result = string(formatted)
		}
	}

	// Create output directory if needed
	dir := filepath.Dir(outputPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	// Write file
	if err := os.WriteFile(outputPath, []byte(result), 0o600); err != nil {
		return fmt.Errorf("failed to write file %s: %w", outputPath, err)
	}

	if formatErr != nil {
		return formatErr
	}

	if e.Verbose {
		fmt.Printf("[TEMPLATE] Generated: %s\n", outputPath)
	}

	return nil
}

// mergeDataWithLambdas merges the data with lambda functions.
func (e *Engine) mergeDataWithLambdas(data any) any {
	// Convert data to map if possible
	dataMap, ok := data.(map[string]any)
	if !ok {
		// Try to use reflection to convert struct to map
		dataMap = structToMap(data)
		if dataMap == nil {
			return data
		}
	}

	// Add lambdas under "lambda" key
	lambdaMap := make(map[string]any)
	for name, fn := range e.Lambdas {
		lambdaMap[name] = fn
	}

	dataMap["lambda"] = lambdaMap

	return dataMap
}

// partialProvider implements mustache.PartialProvider.
type partialProvider struct {
	partials map[string]string
	Verbose  bool
}

func (p *partialProvider) Get(name string) (string, error) {
	if partial, ok := p.partials[name]; ok {
		if p.Verbose {
			fmt.Printf("[TEMPLATE]   -> Using partial: %s\n", name)
		}

		return partial, nil
	}

	return "", fmt.Errorf("partial not found: %s", name)
}

// Helper functions

func toCamelCase(s string) string {
	words := splitWords(s)
	if len(words) == 0 {
		return s
	}

	var b strings.Builder

	b.WriteString(strings.ToLower(words[0]))

	for _, word := range words[1:] {
		if word != "" {
			b.WriteString(strings.ToUpper(word[:1]) + strings.ToLower(word[1:]))
		}
	}

	return b.String()
}

func toPascalCase(s string) string {
	var b strings.Builder

	for _, word := range splitWords(s) {
		if word != "" {
			b.WriteString(strings.ToUpper(word[:1]) + strings.ToLower(word[1:]))
		}
	}

	return b.String()
}

func toSnakeCase(s string) string {
	var b strings.Builder

	for i, word := range splitWords(s) {
		if i > 0 {
			b.WriteString("_")
		}

		b.WriteString(strings.ToLower(word))
	}

	return b.String()
}

func splitWords(s string) []string {
	var (
		words   []string
		current strings.Builder
	)

	for i, r := range s {
		if !isAlphanumeric(r) {
			if current.Len() > 0 {
				words = append(words, current.String())
				current.Reset()
			}

			continue
		}

		if i > 0 && isUpperCase(r) && current.Len() > 0 {
			words = append(words, current.String())
			current.Reset()
		}

		current.WriteRune(r)
	}

	if current.Len() > 0 {
		words = append(words, current.String())
	}

	return words
}

func isAlphanumeric(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}

func isUpperCase(r rune) bool {
	return r >= 'A' && r <= 'Z'
}

func indent(s, prefix string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = prefix + line
		}
	}

	return strings.Join(lines, "\n")
}

// normalizeTypeScript cleans up the whitespace artifacts that Mustache section
// rendering leaves in the generated TypeScript sources, so the output matches
// what a formatter such as Prettier would produce:
//   - trailing whitespace is stripped from every line;
//   - a blank line directly after an opening brace is removed;
//   - a blank line directly before a closing brace is removed;
//   - an empty JSDoc line ("*") directly before the comment close ("*/") is
//     removed;
//   - runs of consecutive blank lines collapse to a single blank line;
//   - leading and trailing blank lines are removed and the file ends with
//     exactly one newline.
func normalizeTypeScript(s string) string {
	raw := strings.Split(s, "\n")
	// Right-trim every line first so blank-line detection is reliable.
	for i, line := range raw {
		raw[i] = strings.TrimRight(line, " \t")
	}

	out := make([]string, 0, len(raw))
	for i, line := range raw {
		if line != "" {
			// An empty JSDoc continuation line ("*") sitting directly before the
			// comment close ("*/") is left behind when a description ends with a
			// trailing newline: drop it.
			if strings.TrimSpace(line) != "*" || !closesComment(raw, i+1) {
				out = append(out, line)
			}

			continue
		}

		// Drop leading blank lines.
		if len(out) == 0 {
			continue
		}

		prev := out[len(out)-1]
		// Drop a blank line right after an opening brace, but keep the "${"
		// template-literal interpolation case intact.
		if strings.HasSuffix(prev, "{") && !strings.HasSuffix(prev, "${") {
			continue
		}
		// Collapse consecutive blank lines.
		if prev == "" {
			continue
		}
		// Drop a blank line right before a closing brace, looking past any
		// further blank lines to the next real line. A blank run that reaches
		// end-of-file is dropped as trailing whitespace.
		next := ""

		for j := i + 1; j < len(raw); j++ {
			if raw[j] != "" {
				next = raw[j]
				break
			}
		}

		if next == "" || strings.HasPrefix(strings.TrimLeft(next, " \t"), "}") {
			continue
		}

		out = append(out, line)
	}

	return strings.Join(out, "\n") + "\n"
}

// indentWithPrefix prefixes each line of s with `spaces` copies of `spacer`
// followed by `prefix` (e.g. " * " for a JSDoc comment body). Blank lines are
// emitted as the indentation plus the trimmed prefix (e.g. " *") so that
// multi-paragraph comments keep a continuous left-hand asterisk rail instead of
// breaking the comment block with empty lines. When indentFirstLine is false the
// first line is left untouched, for callers that emit the opening prefix in the
// template literal themselves.
func indentWithPrefix(s string, spaces int, spacer, prefix string, indentFirstLine bool) string {
	lines := strings.Split(s, "\n")
	indentation := strings.Repeat(spacer, spaces)
	blankLine := indentation + strings.TrimRight(prefix, " ")

	for i, line := range lines {
		if i == 0 && !indentFirstLine {
			continue
		}

		if line == "" {
			lines[i] = blankLine
		} else {
			lines[i] = indentation + prefix + line
		}
	}

	return strings.Join(lines, "\n")
}

// structToMap converts a struct to a map using JSON marshaling.
// This ensures all fields are properly accessible in Mustache templates.
func structToMap(data any) map[string]any {
	if data == nil {
		return nil
	}

	// If already a map, return as is
	if m, ok := data.(map[string]any); ok {
		return m
	}

	// Use JSON marshal/unmarshal for conversion
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return nil
	}

	var result map[string]any
	if err := json.Unmarshal(jsonBytes, &result); err != nil {
		return nil
	}

	return result
}

// ToTemplateData converts any struct or data to a map suitable for template rendering.
func ToTemplateData(data any) map[string]any {
	return structToMap(data)
}

// ConvertSliceToMaps converts a slice of structs to a slice of maps.
func ConvertSliceToMaps(slice any) []map[string]any {
	jsonBytes, err := json.Marshal(slice)
	if err != nil {
		return nil
	}

	var result []map[string]any
	if err := json.Unmarshal(jsonBytes, &result); err != nil {
		return nil
	}

	return result
}

// PreprocessOperationData adds synthetic fields for Mustache template compatibility.
// The Java Mustache library supports ".0" syntax for checking if an array has elements,
// but the Go cbroglie/mustache library does not. This function adds boolean "has*" fields.
func PreprocessOperationData(opMaps []map[string]any) []map[string]any {
	for _, op := range opMaps {
		addHasArrayFlag(op, "allParams", "hasAllParams")
		addHasArrayFlag(op, "queryParams", "hasQueryParams")
		addHasArrayFlag(op, "pathParams", "hasPathParams")
		addHasArrayFlag(op, "headerParams", "hasHeaderParams")
		addHasArrayFlag(op, "cookieParams", "hasCookieParams")
		addHasArrayFlag(op, "bodyParams", "hasBodyParams")
		addHasArrayFlag(op, "formParams", "hasFormParams")
		addHasArrayFlag(op, "requiredParams", "hasRequiredParams")
		addHasArrayFlag(op, "optionalParams", "hasOptionalParams")
		addHasArrayFlag(op, "responses", "hasResponses")
		addHasArrayFlag(op, "produces", "hasProduces")
		addHasArrayFlag(op, "consumes", "hasConsumes")
		addHasArrayFlag(op, "authMethods", "hasAuthMethods")
	}

	return opMaps
}

// PreprocessModelData adds synthetic fields for Mustache template compatibility.
func PreprocessModelData(modelMaps []map[string]any) []map[string]any {
	for _, model := range modelMaps {
		addHasArrayFlag(model, "vars", "hasVars")
		addHasArrayFlag(model, "requiredVars", "hasRequiredVars")
		addHasArrayFlag(model, "optionalVars", "hasOptionalVars")
		addHasArrayFlag(model, "allVars", "hasAllVars")
		addHasArrayFlag(model, "readWriteVars", "hasReadWriteVars")
		addHasArrayFlag(model, "parentVars", "hasParentVars")
		addHasArrayFlag(model, "imports", "hasImports")
	}

	return modelMaps
}

// addHasArrayFlag adds a boolean flag indicating if the array has elements.
func addHasArrayFlag(data map[string]any, arrayKey, flagKey string) {
	if arr, ok := data[arrayKey]; ok && arr != nil {
		switch v := arr.(type) {
		case []any:
			data[flagKey] = len(v) > 0
		case []map[string]any:
			data[flagKey] = len(v) > 0
		case []string:
			data[flagKey] = len(v) > 0
		default:
			data[flagKey] = false
		}
	} else {
		data[flagKey] = false
	}
}

// closesComment reports whether the first non-empty line of raw at or after
// from is a JSDoc close ("*/").
func closesComment(raw []string, from int) bool {
	for _, l := range raw[from:] {
		if l != "" {
			return strings.HasPrefix(strings.TrimLeft(l, " \t"), "*/")
		}
	}

	return false
}
