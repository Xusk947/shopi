package tools

import (
	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
)

// AgentTools holds tool refs per agent. Used to pass the right tools to each agent.
	type AgentTools struct {
		Design  []ai.ToolRef
		Product []ai.ToolRef
		General []ai.ToolRef
	}

// RegisterAll registers all MCP-style tools with Genkit and returns refs per agent.
// Call once at service init; then pass AgentTools to agents.
func RegisterAll(g *genkit.Genkit) AgentTools {
	shopRefs := registerShopTools(g)
	productRefs := registerProductTools(g)
	themeRefs := registerThemeTools(g)
	mediaRefs := registerMediaTools(g)

	return AgentTools{
		Design:  append(append([]ai.ToolRef{}, themeRefs...), shopRefs[1]),     // theme (visual + content) + update_shop
		Product: append(append([]ai.ToolRef{}, productRefs...), mediaRefs...),  // products + media
		General: append([]ai.ToolRef{}, shopRefs...),                           // create_shop, update_shop
	}
}
