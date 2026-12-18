// Package app composes the Krewire Agent application using Krewire Framework
// and ADR-009 feature modules (app/modules/*).
package app

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/krewire/agent/app/modules/assistant"
	"github.com/krewire/krewire"
	"go.krewire.com/ui/styles"
	"go.krewire.com/web/router"
)

// Options configures the Krewire Agent application.
type Options struct {
	Addr   string
	DBPath string
	WebDir string
	Engine *assistant.Engine
}

// New constructs and wires the Krewire Framework Application with all feature modules.
func New(ctx context.Context, opts Options) (*krewire.Application, error) {
	if opts.Addr == "" {
		opts.Addr = ":9010"
	}
	if opts.DBPath == "" {
		opts.DBPath = "/data/agent.db"
	}
	if opts.WebDir == "" {
		opts.WebDir = "web"
	}
	if opts.Engine == nil {
		opts.Engine = assistant.NewFromEnv()
	}

	st, err := assistant.OpenStore(ctx, opts.DBPath)
	if err != nil {
		return nil, err
	}

	mod, err := assistant.NewModule(st, opts.Engine, opts.WebDir)
	if err != nil {
		_ = st.Close()
		return nil, err
	}

	fw := krewire.New(krewire.Config{
		Name: "krewire-agent",
		Addr: opts.Addr,
	})

	fw.Router().Get("/healthz", handleHealth)
	fw.Router().Get("/api/agent/health", handleHealth)
	fw.Router().Get("/assets/krewire.css", handleCSS)

	fw.RegisterModule(mod)
	if err := fw.Boot(ctx); err != nil {
		_ = st.Close()
		return nil, err
	}
	return fw, nil
}

func handleHealth(w http.ResponseWriter, _ *http.Request, _ router.Params) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status":  "ok",
		"service": "krewire-agent",
	})
}

func handleCSS(w http.ResponseWriter, _ *http.Request, _ router.Params) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	_, _ = w.Write([]byte(styles.CSS))
}
