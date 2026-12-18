package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/krewire/agent/internal/engine"
	"github.com/krewire/agent/internal/store"
	"go.krewire.com/ai/providers"
)

func newTestServer(t *testing.T) http.Handler {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "agent.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	eng := engine.NewWithProvider(providers.NewMock("Business & Coding guidance ready."), "mock-1")
	srv, err := NewServer(st, eng, filepath.Join("..", "..", "web"))
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	return srv.Routes()
}

func TestHealthAndHomeSSR(t *testing.T) {
	h := newTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "krewire-agent") {
		t.Fatalf("unexpected /healthz response: %d %s", rec.Code, rec.Body.String())
	}

	reqHome := httptest.NewRequest(http.MethodGet, "/", nil)
	recHome := httptest.NewRecorder()
	h.ServeHTTP(recHome, reqHome)
	if recHome.Code != http.StatusOK || !strings.Contains(recHome.Body.String(), "Krewire Agent") {
		t.Fatalf("unexpected / response: %d %s", recHome.Code, recHome.Body.String())
	}
}

func TestChatPersistsSessionAndReturnsReply(t *testing.T) {
	h := newTestServer(t)

	payload := []byte(`{"mode":"business","prompt":"Draft a Q3 SaaS retention KPI plan"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/agent/chat", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var out struct {
		SessionID string `json:"session_id"`
		Persona   string `json:"persona"`
		Reply     string `json:"reply"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if out.SessionID == "" || out.Persona != "business-analyst" || !strings.Contains(out.Reply, "Business & Coding") {
		t.Fatalf("unexpected chat output: %+v", out)
	}

	reqSess := httptest.NewRequest(http.MethodGet, "/api/agent/sessions", nil)
	recSess := httptest.NewRecorder()
	h.ServeHTTP(recSess, reqSess)
	if recSess.Code != http.StatusOK || !strings.Contains(recSess.Body.String(), out.SessionID) {
		t.Fatalf("expected session %q in list: %s", out.SessionID, recSess.Body.String())
	}
}
