package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/krewire/agent/internal/engine"
	"github.com/krewire/agent/internal/personas"
	"github.com/krewire/agent/internal/store"
	"github.com/krewire/krewire"
	"go.krewire.com/ui/kiw"
	"go.krewire.com/ui/styles"
	"go.krewire.com/web/router"
)

type HomeView struct {
	Title    string
	Sessions []store.Session
}

type Server struct {
	store    *store.Store
	engine   *engine.Engine
	webDir   string
	homeTmpl *template.Template
}

func NewServer(st *store.Store, eng *engine.Engine, webDir string) (*Server, error) {
	tmpl, err := loadLayoutPage(
		filepath.Join(webDir, "layouts", "base.kiw"),
		filepath.Join(webDir, "pages", "index.kiw"),
	)
	if err != nil {
		return nil, err
	}
	return &Server{
		store:    st,
		engine:   eng,
		webDir:   webDir,
		homeTmpl: tmpl,
	}, nil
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
	if _, err := t.Parse(pRes.Body); err != nil {
		return nil, err
	}
	return t, nil
}

func adapt(fn http.HandlerFunc) func(http.ResponseWriter, *http.Request, router.Params) {
	return func(w http.ResponseWriter, r *http.Request, _ router.Params) {
		fn(w, r)
	}
}

func (s *Server) Routes() http.Handler {
	r := router.New()
	r.Get("/healthz", adapt(s.handleHealth))
	r.Get("/api/agent/health", adapt(s.handleHealth))
	r.Get("/assets/krewire.css", adapt(s.handleCSS))
	r.Get("/", adapt(s.handleHome))
	r.Get("/api/agent/personas", adapt(s.handlePersonas))
	r.Get("/api/agent/sessions", adapt(s.handleListSessions))
	r.Post("/api/agent/sessions", adapt(s.handleCreateSession))
	r.Post("/api/agent/chat", adapt(s.handleChat))
	return r
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"service": "krewire-agent",
	})
}

func (s *Server) handleCSS(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	_, _ = w.Write([]byte(styles.CSS))
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	sessions, err := s.store.ListSessions(r.Context(), 20)
	if err != nil {
		http.Error(w, "failed to load sessions", http.StatusInternalServerError)
		return
	}
	var buf bytes.Buffer
	if err := s.homeTmpl.Execute(&buf, HomeView{
		Title:    "Business & Coding Assistant",
		Sessions: sessions,
	}); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(buf.Bytes())
}

func (s *Server) handlePersonas(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"personas": personas.Catalog(),
	})
}

func (s *Server) handleListSessions(w http.ResponseWriter, r *http.Request) {
	sessions, err := s.store.ListSessions(r.Context(), 50)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if sessions == nil {
		sessions = []store.Session{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": sessions})
}

func (s *Server) handleCreateSession(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Title string `json:"title"`
		Mode  string `json:"mode"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	sess, err := s.store.CreateSession(r.Context(), newID(), strings.TrimSpace(body.Title), strings.TrimSpace(body.Mode))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, sess)
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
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
		sess, err := s.store.CreateSession(r.Context(), newID(), title, mode)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		sessionID = sess.ID
	}

	historyRows, err := s.store.ListMessages(r.Context(), sessionID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	req := engine.ChatRequest{
		Mode:   mode,
		Prompt: prompt,
	}
	for _, m := range historyRows {
		req.History = append(req.History, struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		}{Role: m.Role, Content: m.Content})
	}

	resp, err := s.engine.Run(r.Context(), req)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}

	if _, err := s.store.AppendMessage(r.Context(), sessionID, "user", prompt); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if _, err := s.store.AppendMessage(r.Context(), sessionID, "assistant", resp.Reply); err != nil {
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

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbPath := envOr("AGENT_DB_PATH", "/data/agent.db")
	webDir := envOr("WEB_DIR", "web")
	port := envOr("PORT", "9010")

	st, err := store.Open(ctx, dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "krewire-agent: store init: %v\n", err)
		os.Exit(1)
	}
	defer st.Close()

	srv, err := NewServer(st, engine.NewFromEnv(), webDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "krewire-agent: server init: %v\n", err)
		os.Exit(1)
	}

	fw := krewire.New(krewire.Config{
		Name: "krewire-agent",
		Addr: ":" + port,
	})

	httpSrv := &http.Server{
		Addr:              fw.Config().Addr,
		Handler:           srv.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutCtx)
	}()

	fmt.Printf("krewire-agent listening on %s\n", httpSrv.Addr)
	if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		fmt.Fprintf(os.Stderr, "krewire-agent: serve: %v\n", err)
		os.Exit(1)
	}
}
