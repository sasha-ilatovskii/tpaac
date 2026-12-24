package tpaacmcp

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Config struct {
	Roots        []string
	TemplatesDir string
	Version      string
	PublicURL    string
}

type Server struct {
	config      Config
	guard       *pathGuard
	mu          sync.Mutex
	projects    map[string]string
	outputs     map[string]string
	observedURL string
}

func New(config Config) (*Server, error) {
	guard, err := newPathGuard(config.Roots)
	if err != nil {
		return nil, err
	}
	return &Server{
		config:   config,
		guard:    guard,
		projects: map[string]string{},
		outputs:  map[string]string{},
	}, nil
}

func (s *Server) Run(ctx context.Context) error {
	return s.MCPServer().Run(ctx, &mcp.StdioTransport{})
}

func (s *Server) RunHTTP(ctx context.Context, addr string, token string, allowTunnel bool) error {
	if token == "" {
		fmt.Fprintln(os.Stderr, "tpaac: warning: mcp-http started without --token; use only for local development")
	}
	if allowTunnel && token == "" {
		fmt.Fprintln(os.Stderr, "tpaac: warning: --allow-tunnel without --token exposes TPAAC MCP tools to anyone who can reach the tunnel")
	}
	httpServer := &http.Server{
		Addr:    addr,
		Handler: s.HTTPHandler(token, allowTunnel),
	}
	errCh := make(chan error, 1)
	go func() {
		err := httpServer.ListenAndServe()
		if err == http.ErrServerClosed {
			err = nil
		}
		errCh <- err
	}()

	select {
	case <-ctx.Done():
		if err := httpServer.Shutdown(context.Background()); err != nil {
			return err
		}
		return ctx.Err()
	case err := <-errCh:
		return err
	}
}

func (s *Server) HTTPHandler(token string, allowTunnel bool) http.Handler {
	mcpServer := s.MCPServer()
	mcpHandler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return mcpServer
	}, &mcp.StreamableHTTPOptions{
		// HTTPS tunnels forward an external Host header to a localhost listener.
		// Keep SDK localhost protection enabled unless tunnel use is explicit or
		// the MCP endpoint is bearer-token protected.
		DisableLocalhostProtection: allowTunnel || token != "",
	})

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.Handle("/mcp", bearerAuth(token, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.noteRequestBaseURL(r)
		mcpHandler.ServeHTTP(w, r)
	})))
	mux.HandleFunc("/downloads/", s.serveDownload)
	return mux
}

func (s *Server) MCPServer() *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "tpaac", Version: s.config.Version}, nil)
	s.register(server)
	return server
}

func bearerAuth(token string, next http.Handler) http.Handler {
	if token == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const prefix = "Bearer "
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, prefix) || strings.TrimPrefix(auth, prefix) != token {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) registerProject(projectDir string) (string, error) {
	abs, err := filepath.Abs(projectDir)
	if err != nil {
		return "", err
	}
	resolved, err := resolveExistingPrefix(abs)
	if err != nil {
		return "", err
	}
	if !s.guard.inRoot(resolved) {
		return "", fmt.Errorf("project %s is outside allowed roots", projectDir)
	}
	projectID := stableProjectID(resolved)
	s.mu.Lock()
	s.projects[projectID] = resolved
	s.mu.Unlock()
	return projectID, nil
}

func (s *Server) projectDirForID(projectID string) (string, error) {
	if projectID == "" {
		return "", fmt.Errorf("projectId is required")
	}
	s.mu.Lock()
	projectDir, ok := s.projects[projectID]
	s.mu.Unlock()
	if !ok {
		return "", fmt.Errorf("unknown projectId %q; call tpaac_open_project or tpaac_init_project first", projectID)
	}
	return projectDir, nil
}

func stableProjectID(projectDir string) string {
	base := filepath.Base(projectDir)
	if base == "." || base == string(filepath.Separator) || base == "" {
		base = "project"
	}
	base = strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			return r
		case r == '-', r == '_':
			return r
		default:
			return '-'
		}
	}, base)
	sum := sha1.Sum([]byte(projectDir))
	return fmt.Sprintf("%s-%s", strings.Trim(base, "-"), hex.EncodeToString(sum[:])[:8])
}

func (s *Server) displayProjectPath(projectDir string) string {
	for _, root := range s.guard.roots {
		if rel, err := filepath.Rel(root, projectDir); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			if rel == "." {
				return "."
			}
			return filepath.ToSlash(rel)
		}
	}
	return filepath.Base(projectDir)
}

func (s *Server) noteRequestBaseURL(r *http.Request) {
	if s.config.PublicURL != "" {
		return
	}
	scheme := r.Header.Get("X-Forwarded-Proto")
	if scheme == "" {
		if r.TLS != nil {
			scheme = "https"
		} else {
			scheme = "http"
		}
	}
	host := r.Header.Get("X-Forwarded-Host")
	if host == "" {
		host = r.Host
	}
	if host == "" {
		return
	}
	s.mu.Lock()
	s.observedURL = strings.TrimRight(scheme+"://"+host, "/")
	s.mu.Unlock()
}

func (s *Server) baseURL() string {
	if s.config.PublicURL != "" {
		return strings.TrimRight(s.config.PublicURL, "/")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.observedURL
}

func (s *Server) registerOutput(path string) (string, string) {
	abs, _ := filepath.Abs(path)
	id := stableOutputID(abs)
	s.mu.Lock()
	s.outputs[id] = abs
	s.mu.Unlock()
	return id, filepath.Base(abs)
}

func stableOutputID(path string) string {
	sum := sha1.Sum([]byte(path))
	return hex.EncodeToString(sum[:])[:12]
}

func (s *Server) serveDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/downloads/"), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" || filepath.Base(parts[1]) != parts[1] || filepath.Ext(parts[1]) != ".tosc" {
		http.NotFound(w, r)
		return
	}
	s.mu.Lock()
	path, ok := s.outputs[parts[0]]
	s.mu.Unlock()
	if !ok || filepath.Base(path) != parts[1] {
		http.NotFound(w, r)
		return
	}
	if _, err := s.guard.allowPath(path); err != nil {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename=%q`, filepath.Base(path)))
	http.ServeFile(w, r, path)
}

func (s *Server) register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{Name: "tpaac_list_roots", Description: "List filesystem roots where TPAAC MCP tools are allowed to read, write, validate, and build projects."}, s.ListRoots)
	mcp.AddTool(server, &mcp.Tool{Name: "tpaac_list_templates", Description: "List TPAAC project templates from the configured templates directory."}, s.ListTemplates)
	mcp.AddTool(server, &mcp.Tool{Name: "tpaac_open_project", Description: "Open an existing TPAAC project and return a projectId for handle-based tools."}, s.OpenProject)
	mcp.AddTool(server, &mcp.Tool{Name: "tpaac_init_project", Description: "Create a TPAAC project from a template."}, s.InitProject)
	mcp.AddTool(server, &mcp.Tool{Name: "tpaac_validate_project", Description: "Validate a TPAAC project and Lua bundle references."}, s.ValidateProject)
	mcp.AddTool(server, &mcp.Tool{Name: "tpaac_build_project", Description: "Build a TPAAC project into a .tosc file."}, s.BuildProject)
	mcp.AddTool(server, &mcp.Tool{Name: "tpaac_read_project_summary", Description: "Summarize project Jsonnet files, Lua scripts, imports, and generated files."}, s.ReadProjectSummary)
	mcp.AddTool(server, &mcp.Tool{Name: "tpaac_read_project_file", Description: "Read a Jsonnet or Lua file inside a TPAAC project."}, s.ReadProjectFile)
	mcp.AddTool(server, &mcp.Tool{Name: "tpaac_write_project_file", Description: "Create or replace a Jsonnet source file or an advanced Lua behavior file inside a TPAAC project. Use Lua for custom behavior, not simple OSC/MIDI sends."}, s.WriteProjectFile)
	mcp.AddTool(server, &mcp.Tool{Name: "tpaac_list_node_helpers", Description: "List Jsonnet node helper functions. Controls/nodes are the primary TouchOSC structure."}, s.ListNodeHelpers)
	mcp.AddTool(server, &mcp.Tool{Name: "tpaac_list_message_helpers", Description: "List TouchOSC message helper functions. This is the preferred mechanism for simple OSC/MIDI output; inspect before adding Lua for routing."}, s.ListMessageHelpers)
	mcp.AddTool(server, &mcp.Tool{Name: "tpaac_list_option_keys", Description: "List known Jsonnet option keys, optionally filtered by control type."}, s.ListOptionKeys)

	for _, resource := range docResources {
		r := resource
		server.AddResource(&mcp.Resource{Name: r.Name, URI: r.URI, MIMEType: "text/markdown", Description: r.Description}, s.readResource)
	}
	for _, resource := range schemaResources {
		r := resource
		server.AddResource(&mcp.Resource{Name: r.Name, URI: r.URI, MIMEType: "application/json", Description: r.Description}, s.readResource)
	}

	server.AddPrompt(&mcp.Prompt{Name: "create_tpaac_project", Description: "Guide an agent through creating, validating, and building a TPAAC project."}, createPrompt)
	server.AddPrompt(&mcp.Prompt{Name: "edit_tpaac_project", Description: "Guide an agent through inspecting, editing, validating, and building a TPAAC project."}, editPrompt)
}

func (s *Server) readResource(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	text, mimeType, err := resourceText(req.Params.URI)
	if err != nil {
		return nil, err
	}
	return &mcp.ReadResourceResult{
		Contents: []*mcp.ResourceContents{{URI: req.Params.URI, MIMEType: mimeType, Text: text}},
	}, nil
}

func createPrompt(_ context.Context, _ *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	return promptResult("Create a TPAAC project", "Initialize a project from a template with `tpaac_init_project` and keep the returned `projectId`. Use `projectId` for summary, read, write, validate, and build calls. Treat TouchOSC as a node tree plus messages: create controls with node helpers and prefer TouchOSC messages in `project.jsonnet` for simple OSC/MIDI output. Inspect `tpaac_list_message_helpers` before creating Lua for OSC/MIDI routing. Avoid reading, copying, or writing `lua/*.lua` unless the task needs custom state, transformations, dynamic behavior, or callbacks. When common advanced logic is needed by several scripts, use `t.sharedScript(name, \"lua/shared/name.lua\")` in `t.project(..., sharedScripts=[...])`; call TouchOSC `require(name)` only from a control/root script, never from the Shared Script. Run `tpaac_validate_project` after meaningful edits, then `tpaac_build_project` and report the generated `.tosc` path or downloadUrl.")
}

func editPrompt(_ context.Context, _ *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	return promptResult("Edit a TPAAC project", "Open the project with `tpaac_open_project` if you do not already have a `projectId`. Inspect it with `tpaac_read_project_summary` and targeted `tpaac_read_project_file` calls. Treat TouchOSC as a node tree plus messages: prefer TouchOSC messages in `project.jsonnet` for simple OSC/MIDI output. Inspect `tpaac_list_message_helpers` before adding Lua for routing. Avoid reading, copying, or writing `lua/*.lua` unless the task needs custom state, transformations, dynamic behavior, or callbacks. Use `t.sharedScript(name, \"lua/shared/name.lua\")` in `t.project(..., sharedScripts=[...])` only for common advanced Lua. TouchOSC `require(name)` belongs in a control/root script and is forbidden inside a Shared Script. Edit only Jsonnet/Lua source files, validate with `tpaac_validate_project`, then build with `tpaac_build_project` and report the `.tosc` path or downloadUrl.")
}

func promptResult(description, text string) (*mcp.GetPromptResult, error) {
	return &mcp.GetPromptResult{
		Description: description,
		Messages: []*mcp.PromptMessage{{
			Role:    "user",
			Content: &mcp.TextContent{Text: text},
		}},
	}, nil
}

func diagnosticsFromError(err error) []string {
	if err == nil {
		return nil
	}
	return []string{fmt.Sprint(err)}
}
