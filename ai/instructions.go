package ai

import (
	"embed"
	"strings"
)

//go:embed rules/*.md skills/*.md
var instructionsFS embed.FS

// Role determines which instruction blocks are included in the system prompt.
// Empty or "default" = all (orchestrator + mdx + design). "mdx" = orchestrator + mdx. "design" = orchestrator + design.
type InstructionRole string

const (
	RoleDefault InstructionRole = ""        // all instructions for main agent
	RoleMDX     InstructionRole = "mdx"     // orchestrator + mdx-and-pages
	RoleDesign  InstructionRole = "design"  // orchestrator + design-colors
)

// LoadInstructions returns the combined instruction text for the given role.
// Used to build the agent system prompt. Rules and skills are loaded from embedded .md files.
func LoadInstructions(role InstructionRole) string {
	var out []string

	// Orchestrator rule: always include so the agent knows how to delegate
	if b, err := instructionsFS.ReadFile("rules/orchestrator.md"); err == nil {
		out = append(out, string(b))
	}

	switch role {
	case RoleMDX:
		if b, err := instructionsFS.ReadFile("rules/mdx-and-pages.md"); err == nil {
			out = append(out, string(b))
		}
	case RoleDesign:
		if b, err := instructionsFS.ReadFile("skills/design-colors.md"); err == nil {
			out = append(out, string(b))
		}
	default:
		// RoleDefault: include all
		if b, err := instructionsFS.ReadFile("rules/mdx-and-pages.md"); err == nil {
			out = append(out, string(b))
		}
		if b, err := instructionsFS.ReadFile("skills/design-colors.md"); err == nil {
			out = append(out, string(b))
		}
	}

	return strings.TrimSpace(strings.Join(out, "\n\n---\n\n"))
}
