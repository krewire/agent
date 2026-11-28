# Getting Started with Krewire Agent

This guide demonstrates how to embed and configure `github.com/krewire/agent` in your Go services and autonomous workflows.

## Installation

Add the core agent module to your Go project:

```bash
go get github.com/krewire/agent/core
```

## Basic Autonomous Agent Example

Initialize an agent with an LLM provider and execute a prompt:

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/krewire/agent/core/agent"
	"github.com/krewire/agent/core/providers"
)

func main() {
	ctx := context.Background()

	// 1. Initialize an LLM provider driver (e.g. OpenAI or mock for testing)
	provider := providers.NewMockProvider()
	provider.RegisterResponse("Hello!", "Hello! I am your Krewire autonomous assistant.")

	// 2. Configure the agent runtime
	runner := agent.NewAgent(
		agent.WithName("krewire-assistant"),
		agent.WithProvider(provider),
	)

	// 3. Execute prompt
	response, err := runner.Execute(ctx, "Hello!")
	if err != nil {
		log.Fatalf("execution failed: %v", err)
	}

	fmt.Println(response.Content)
}
```

## Running Quality Gates

Verify code cleanliness, tests, and build invariants:

```bash
cd agent
gofmt -l .
go vet ./...
go test -v ./...
CGO_ENABLED=0 go build ./...
```
