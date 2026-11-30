// Package proofreader holds the prompt and the output schema given to claude.
package proofreader

import _ "embed"

//go:embed prompts/proofread.md
var SystemPrompt string

//go:embed prompts/edits.schema.json
var EditsSchema string
