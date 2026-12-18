// Package engine coordinates Krewire Agent's Business & Coding Assistant runs
// by composing go.krewire.com/ai/agent, go.krewire.com/ai/providers, and memory.
package engine

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/krewire/agent/internal/personas"
	"go.krewire.com/ai/agent"
	"go.krewire.com/ai/core"
	"go.krewire.com/ai/memory"
	"go.krewire.com/ai/providers"
)

// ChatRequest describes a single assistant prompt turn.
type ChatRequest struct {
	Mode    string `json:"mode"`
	Prompt  string `json:"prompt"`
	History []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"history,omitempty"`
}

// ChatResponse returns the assistant's structured answer and metadata.
type ChatResponse struct {
	Mode     string `json:"mode"`
	Persona  string `json:"persona"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Reply    string `json:"reply"`
	Steps    int    `json:"steps"`
}

// Engine executes multi-mode Business & Coding Assistant turns.
type Engine struct {
	provider ai.Provider
	model    string
}

// NewFromEnv initializes an Engine using environment configuration, falling back to
// an offline deterministic provider when no external LLM API key is configured.
func NewFromEnv() *Engine {
	model := strings.TrimSpace(os.Getenv("AGENT_MODEL"))
	switch strings.ToLower(strings.TrimSpace(os.Getenv("AGENT_PROVIDER"))) {
	case "openai":
		if key := strings.TrimSpace(os.Getenv("OPENAI_API_KEY")); key != "" {
			if model == "" {
				model = "gpt-4o-mini"
			}
			return &Engine{provider: providers.NewOpenAI(key), model: model}
		}
	case "anthropic":
		if key := strings.TrimSpace(os.Getenv("ANTHROPIC_API_KEY")); key != "" {
			if model == "" {
				model = "claude-3-5-sonnet-latest"
			}
			return &Engine{provider: providers.NewAnthropic(key), model: model}
		}
	case "gemini":
		if key := strings.TrimSpace(os.Getenv("GEMINI_API_KEY")); key != "" {
			if model == "" {
				model = "gemini-2.5-flash"
			}
			return &Engine{provider: providers.NewGemini(key), model: model}
		}
	case "ollama":
		if model == "" {
			model = "llama3.2"
		}
		return &Engine{
			provider: providers.NewOllama(func(p *providers.OllamaProvider) {
				if u := strings.TrimSpace(os.Getenv("OLLAMA_URL")); u != "" {
					p.BaseURL = u
				}
			}),
			model: model,
		}
	}

	if model == "" {
		model = "krewire-local"
	}
	return &Engine{
		provider: &offlineAssistantProvider{},
		model:    model,
	}
}

// NewWithProvider initializes an Engine with an explicit ai.Provider (for custom wiring or tests).
func NewWithProvider(p ai.Provider, model string) *Engine {
	if model == "" {
		model = "default"
	}
	return &Engine{provider: p, model: model}
}

// Run executes a single assistant turn using the resolved persona and conversation history.
func (e *Engine) Run(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		return nil, fmt.Errorf("engine: prompt is required")
	}

	p := personas.Resolve(req.Mode)
	mem := memory.NewTokenBuffer(p.Instructions)
	for _, h := range req.History {
		switch strings.ToLower(strings.TrimSpace(h.Role)) {
		case "assistant":
			mem.Add(ai.AssistantMessage(h.Content))
		case "user":
			mem.Add(ai.UserMessage(h.Content))
		}
	}

	ag, err := agent.New(
		agent.WithProvider(e.provider),
		agent.WithModel(e.model),
		agent.WithPersona(p),
		agent.WithMemory(mem),
		agent.WithMaxSteps(8),
		agent.WithSecurityProfile(agent.ProfileReadOnly),
	)
	if err != nil {
		return nil, fmt.Errorf("engine: init agent: %w", err)
	}

	res, err := ag.Run(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("engine: run: %w", err)
	}

	mode := strings.TrimSpace(req.Mode)
	if mode == "" {
		mode = "hybrid"
	}

	return &ChatResponse{
		Mode:     mode,
		Persona:  p.Name,
		Provider: e.provider.Name(),
		Model:    e.model,
		Reply:    res.Content,
		Steps:    res.StepsTaken,
	}, nil
}

// offlineAssistantProvider provides a structured, deterministic Business & Coding response
// when no external LLM provider credentials are configured.
type offlineAssistantProvider struct{}

func (o *offlineAssistantProvider) Name() string { return "krewire-offline" }

func (o *offlineAssistantProvider) Complete(_ context.Context, req ai.CompletionRequest) (*ai.CompletionResponse, error) {
	var lastUser string
	var sys string
	for _, m := range req.Messages {
		switch m.Role {
		case ai.RoleSystem:
			sys = m.Content
		case ai.RoleUser:
			lastUser = m.Content
		}
	}
	modeLabel := "Hybrid (Business & Coding)"
	if strings.Contains(sys, "Business Mode") {
		modeLabel = "Business Analyst"
	} else if strings.Contains(sys, "coding assistant") {
		modeLabel = "Coding Assistant"
	}

	reply := fmt.Sprintf("[%s] Received: %q. Configure AGENT_PROVIDER (openai|anthropic|gemini|ollama) and API key to enable live LLM reasoning.", modeLabel, lastUser)
	return &ai.CompletionResponse{
		Content:      reply,
		FinishReason: "stop",
	}, nil
}

func (o *offlineAssistantProvider) Stream(_ context.Context, req ai.CompletionRequest) (<-chan ai.StreamChunk, error) {
	resp, err := o.Complete(context.Background(), req)
	if err != nil {
		return nil, err
	}
	ch := make(chan ai.StreamChunk, 2)
	ch <- ai.StreamChunk{Delta: resp.Content}
	ch <- ai.StreamChunk{Done: true}
	close(ch)
	return ch, nil
}
