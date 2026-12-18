// Package assistant implements the Business & Coding Assistant vertical slice
// (ADR-009) as a krewire.Module.
package assistant

import (
	"context"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"

	"github.com/krewire/krewire"
	"go.krewire.com/ui/kiw"
)

// Module wires the Business & Coding Assistant domain into a Krewire Framework application.
type Module struct {
	store    *Store
	engine   *Engine
	webDir   string
	homeTmpl *template.Template
}

// NewModule initializes the assistant module with its isolated SQLite ORM store,
// AI engine, and .kiw SSR template.
func NewModule(st *Store, eng *Engine, webDir string) (*Module, error) {
	tmpl, err := loadLayoutPage(
		filepath.Join(webDir, "layouts", "base.kiw"),
		filepath.Join(webDir, "pages", "index.kiw"),
	)
	if err != nil {
		return nil, err
	}
	return &Module{
		store:    st,
		engine:   eng,
		webDir:   webDir,
		homeTmpl: tmpl,
	}, nil
}

func (m *Module) Name() string { return "assistant" }

func (m *Module) Register(app *krewire.Application) error {
	m.RegisterRoutes(app)
	return nil
}

func (m *Module) Boot(_ context.Context, _ *krewire.Application) error { return nil }

func (m *Module) Shutdown(_ context.Context) error {
	return m.store.Close()
}

func loadLayoutPage(layoutPath, pagePath string) (*template.Template, error) {
	lRaw, err := os.ReadFile(layoutPath)
	if err != nil {
		return nil, fmt.Errorf("read layout %s: %w", layoutPath, err)
	}
	pRaw, err := os.ReadFile(pagePath)
	if err != nil {
		return nil, fmt.Errorf("read page %s: %w", pagePath, err)
	}
	lRes, err := kiw.ParseKiw(string(lRaw))
	if err != nil {
		return nil, fmt.Errorf("parse layout %s: %w", layoutPath, err)
	}
	pRes, err := kiw.ParseKiw(string(pRaw))
	if err != nil {
		return nil, fmt.Errorf("parse page %s: %w", pagePath, err)
	}
	t, err := template.New("layout").Parse(lRes.Body)
	if err != nil {
		return nil, err
	}
	if _, err := t.Parse(strings.TrimSpace(pRes.Body)); err != nil {
		return nil, err
	}
	return t, nil
}
