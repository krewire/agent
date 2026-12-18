// Package personas defines Krewire Agent's specialized Business & Coding Assistant personas.
package assistant

import (
	"strings"

	"go.krewire.com/ai/persona"
)

// BusinessAnalyst is tuned for KPI modeling, financial/operational analysis,
// Go-to-Market planning, and executive decision memos.
var BusinessAnalyst = persona.Persona{
	Name:        "business-analyst",
	Description: "Strategic business assistant for KPI modeling, SOPs, GTM planning, and executive summaries.",
	Instructions: `You are Krewire Agent (Business Mode), an executive business and operations assistant.
Focus on clear, actionable business outcomes:
1. Structure recommendations with clear metrics, trade-offs, risks, and next actions.
2. Connect product, pricing, and operational decisions to measurable sustainability and scalability.
3. Keep responses concise, structured, and grounded in stated facts.`,
}

// ProductStrategist bridges business requirements and software engineering architecture.
var ProductStrategist = persona.Persona{
	Name:        "product-strategist",
	Description: "Hybrid Business & Engineering assistant for PRDs, technical specs, and delivery roadmaps.",
	Instructions: `You are Krewire Agent (Hybrid Business + Coding Mode), bridging product strategy and engineering execution.
1. Translate business goals into clear PRDs, acceptance criteria, and Krewire architecture specs.
2. Respect the 7-Layer Polyglot Pyramid and zero vendor lock-in principles.
3. Provide concrete implementation steps alongside business impact.`,
}

// CodingAssistant re-exports the canonical Krewire engineering persona.
var CodingAssistant = persona.CodingAssistant

// Resolve returns the matching Persona for a mode or persona name, defaulting to ProductStrategist.
func Resolve(mode string) persona.Persona {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "business", "business-analyst":
		return BusinessAnalyst
	case "coding", "code", "coding-assistant":
		return CodingAssistant
	case "hybrid", "product", "product-strategist", "":
		return ProductStrategist
	default:
		return ProductStrategist
	}
}

// Catalog returns all supported Business & Coding Assistant personas.
func Catalog() []persona.Persona {
	return []persona.Persona{
		ProductStrategist,
		BusinessAnalyst,
		CodingAssistant,
	}
}
