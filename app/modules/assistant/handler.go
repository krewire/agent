package assistant

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/krewire/krewire"
	"go.krewire.com/web/router"
)

type homeView struct {
	Title    string
	Sessions []Session
}

func adapt(fn http.HandlerFunc) func(http.ResponseWriter, *http.Request, router.Params) {
	return func(w http.ResponseWriter, r *http.Request, _ router.Params) {
		fn(w, r)
	}
}

// RegisterRoutes mounts assistant SSR and JSON API endpoints on the Krewire Application.
func (m *Module) RegisterRoutes(app *krewire.Application) {
	r := app.Router()
	r.Get("/", adapt(m.handleHome))
	r.Get("/api/agent/personas", adapt(m.handlePersonas))
	r.Get("/api/agent/sessions", adapt(m.handleListSessions))
	r.Post("/api/agent/sessions", adapt(m.handleCreateSession))
	r.Post("/api/agent/chat", adapt(m.handleChat))
}

func (m *Module) handleHome(w http.ResponseWriter, r *http.Request) {
	sessions, err := m.store.ListSessions(r.Context(), 20)
	if err != nil {
		http.Error(w, "failed to load sessions", http.StatusInternalServerError)
		return
	}
	var buf bytes.Buffer
	if err := m.homeTmpl.Execute(&buf, homeView{
		Title:    "Business & Coding Assistant",
		Sessions: sessions,
	}); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(buf.Bytes())
}

func (m *Module) handlePersonas(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"personas": Catalog(),
	})
}

func (m *Module) handleListSessions(w http.ResponseWriter, r *http.Request) {
	sessions, err := m.store.ListSessions(r.Context(), 50)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if sessions == nil {
		sessions = []Session{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": sessions})
}

func (m *Module) handleCreateSession(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Title string `json:"title"`
		Mode  string `json:"mode"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	sess, err := m.store.CreateSession(r.Context(), newID(), strings.TrimSpace(body.Title), strings.TrimSpace(body.Mode))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, sess)
}

func (m *Module) handleChat(w http.ResponseWriter, r *http.Request) {
	var body struct {
		SessionID string `json:"session_id"`
		Mode      string `json:"mode"`
		Prompt    string `json:"prompt"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<10)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	prompt := strings.TrimSpace(body.Prompt)
	if prompt == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "prompt is required"})
		return
	}
	mode := strings.TrimSpace(body.Mode)
	if mode == "" {
		mode = "hybrid"
	}

	sessionID := strings.TrimSpace(body.SessionID)
	if sessionID == "" {
		title := prompt
		if len(title) > 48 {
			title = title[:48] + "..."
		}
		sess, err := m.store.CreateSession(r.Context(), newID(), title, mode)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		sessionID = sess.ID
	}

	historyRows, err := m.store.ListMessages(r.Context(), sessionID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	req := ChatRequest{
		Mode:   mode,
		Prompt: prompt,
	}
	for _, msg := range historyRows {
		req.History = append(req.History, struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		}{Role: msg.Role, Content: msg.Content})
	}

	resp, err := m.engine.Run(r.Context(), req)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}

	if _, err := m.store.AppendMessage(r.Context(), sessionID, "user", prompt); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if _, err := m.store.AppendMessage(r.Context(), sessionID, "assistant", resp.Reply); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"session_id": sessionID,
		"mode":       resp.Mode,
		"persona":    resp.Persona,
		"provider":   resp.Provider,
		"model":      resp.Model,
		"reply":      resp.Reply,
		"steps":      resp.Steps,
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func newID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
