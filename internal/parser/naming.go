package parser

import (
	"strconv"
	"strings"
	"unicode"
)

// escapeUnsafeChars maps comment delimiters in spec description text to
// harmless variants so they cannot terminate a generated doc comment early
// (e.g. a Kubernetes description containing "'*/scale'"), mirroring upstream
// AbstractTypeScriptClientCodegen.escapeUnsafeCharacters: one replacement
// after the other, as one pass would turn "/*/*" into "/_*/_*", which holds
// a "*/" again.
func escapeUnsafeChars(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "*/", "*_/"), "/*", "/_*")
}

func toCamelCase(s string) string {
	words := splitWords(s)
	if len(words) == 0 {
		return s
	}

	var b strings.Builder

	b.WriteString(strings.ToLower(words[0]))

	for _, word := range words[1:] {
		b.WriteString(titleWord(word))
	}

	return b.String()
}

func toPascalCase(s string) string {
	var b strings.Builder

	for _, word := range splitWords(s) {
		b.WriteString(titleWord(word))
	}

	return b.String()
}

// titleWord lower-cases an ASCII word and upper-cases its first letter, past
// any leading digits ("2fa" -> "2Fa"), as cases.Title does for such words.
func titleWord(word string) string {
	word = strings.ToLower(word)

	i := strings.IndexFunc(word, unicode.IsLetter)
	if i < 0 {
		return word
	}

	return word[:i] + strings.ToUpper(word[i:i+1]) + word[i+1:]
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

// splitWords splits s on non-alphanumeric characters and camelCase boundaries.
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

// sanitizeTag converts a URL path into a valid PascalCase identifier, used to
// synthesize an operation ID when the spec doesn't provide one.
func sanitizeTag(path string) string {
	// Convert path to a valid identifier
	path = strings.ReplaceAll(path, "/", "_")
	path = strings.ReplaceAll(path, "{", "")
	path = strings.ReplaceAll(path, "}", "")
	path = strings.ReplaceAll(path, "-", "_")

	return toPascalCase(path)
}

// toEnumVarName builds the member name (key) for a generated enum entry. TypeScript-fetch
// uses PascalCase member names (matching upstream openapi-generator's default
// ENUM_PROPERTY_NAMING of PascalCase), while the caller preserves the underlying string
// value verbatim — so CALL_CENTRUM yields the key CallCentrum mapped to 'CALL_CENTRUM'.
//
// It replicates camelize(underscore(value)): a separator is inserted at camelCase
// boundaries, the whole string is lower-cased so SCREAMING_SNAKE_CASE runs collapse into
// single words (the camelCase splitter would otherwise fragment them into individual
// letters, e.g. ODPOCTAR -> O,D,P,... -> ODPOCTAR), then each word is Title-cased.
func toEnumVarName(value string) string {
	// Spell out "+" so values such as "C+" survive the alphanumeric-only word split,
	// and a negative number's sign so -1 does not collide with 1.
	value = strings.ReplaceAll(value, "+", "_plus")
	if n, err := strconv.ParseFloat(value, 64); err == nil && n < 0 {
		value = "minus" + strings.TrimPrefix(value, "-")
	}

	var (
		b    strings.Builder
		prev rune
	)
	for i, r := range value {
		if i > 0 && isUpperCase(r) && ((prev >= 'a' && prev <= 'z') || (prev >= '0' && prev <= '9')) {
			b.WriteByte('_')
		}

		b.WriteRune(r)
		prev = r
	}

	name := toPascalCase(strings.ToLower(b.String()))
	if name == "" {
		name = unicodePascalCase(value)
	}

	if name == "" {
		return "Empty"
	}
	// Ensure the result is a valid identifier start.
	if name[0] >= '0' && name[0] <= '9' {
		name = "_" + name
	}

	return name
}

// unicodePascalCase is value's words of letters, their combining marks and
// digits in any script, each with a capital first letter: a TypeScript or Go
// name may hold any letter, so "Москва" names itself instead of falling back
// to Empty.
func unicodePascalCase(value string) string {
	isSeparator := func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsMark(r) && !unicode.IsDigit(r)
	}

	var b strings.Builder

	for _, word := range strings.FieldsFunc(value, isSeparator) {
		runes := []rune(word)
		runes[0] = unicode.ToUpper(runes[0])
		b.WriteString(string(runes))
	}

	return b.String()
}
