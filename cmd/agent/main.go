package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/krewire/agent/app"
)

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	fw, err := app.New(ctx, app.Options{
		Addr:   ":" + envOr("PORT", "9010"),
		DBPath: envOr("AGENT_DB_PATH", "/data/agent.db"),
		WebDir: envOr("WEB_DIR", "web"),
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "krewire-agent: init: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("krewire-agent listening on %s\n", fw.Config().Addr)
	if err := fw.Run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "krewire-agent: run: %v\n", err)
		os.Exit(1)
	}
}
