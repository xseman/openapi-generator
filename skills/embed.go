// Package skills provides the agent skill embedded in the binary.
package skills

import _ "embed"

// Guide is the SKILL.md that teaches an agent to drive openapi-generator.
//
//go:embed openapi-generator/SKILL.md
var Guide string
