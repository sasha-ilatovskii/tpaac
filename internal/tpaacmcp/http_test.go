package tpaacmcp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestHTTPHandlerHealthzDoesNotRequireToken(t *testing.T) {
	server, err := New(Config{Roots: []string{t.TempDir()}, Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	server.HTTPHandler("secret", false).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK || rec.Body.String() != "ok\n" {
		t.Fatalf("healthz = %d %q", rec.Code, rec.Body.String())
	}
}

func TestHTTPHandlerAllowsMCPWithoutToken(t *testing.T) {
	server, err := New(Config{Roots: []string{t.TempDir()}, Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	rec := httptest.NewRecorder()

	server.HTTPHandler("", false).ServeHTTP(rec, req)

	if rec.Code == http.StatusUnauthorized {
		t.Fatal("expected mcp route to allow request without configured token")
	}
}

func TestHTTPHandlerRejectsMCPWithoutBearerToken(t *testing.T) {
	server, err := New(Config{Roots: []string{t.TempDir()}, Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	rec := httptest.NewRecorder()

	server.HTTPHandler("secret", false).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected unauthorized, got %d", rec.Code)
	}
}

func TestHTTPHandlerRejectsWrongBearerToken(t *testing.T) {
	server, err := New(Config{Roots: []string{t.TempDir()}, Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	req.Header.Set("Authorization", "Bearer wrong")
	rec := httptest.NewRecorder()

	server.HTTPHandler("secret", false).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected unauthorized, got %d", rec.Code)
	}
}

func TestHTTPHandlerAcceptsBearerToken(t *testing.T) {
	server, err := New(Config{Roots: []string{t.TempDir()}, Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	req.Header.Set("Authorization", "Bearer secret")
	rec := httptest.NewRecorder()

	server.HTTPHandler("secret", false).ServeHTTP(rec, req)

	if rec.Code == http.StatusUnauthorized {
		t.Fatal("expected correct bearer token to pass auth middleware")
	}
}

func TestBuildRegistersDownloadURL(t *testing.T) {
	root := t.TempDir()
	writeProject(t, root)
	server, err := New(Config{Roots: []string{root}, Version: "test", PublicURL: "https://example.test"})
	if err != nil {
		t.Fatal(err)
	}
	_, opened, err := server.OpenProject(context.Background(), nil, OpenProjectInput{Path: root})
	if err != nil {
		t.Fatal(err)
	}
	_, build, err := server.BuildProject(context.Background(), nil, BuildProjectInput{ProjectID: opened.ProjectID})
	if err != nil {
		t.Fatal(err)
	}
	if build.DownloadURL == "" || !strings.HasPrefix(build.DownloadURL, "https://example.test/downloads/") {
		t.Fatalf("unexpected download URL: %+v", build)
	}
	req := httptest.NewRequest(http.MethodGet, strings.TrimPrefix(build.DownloadURL, "https://example.test"), nil)
	rec := httptest.NewRecorder()

	server.HTTPHandler("", true).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("download = %d %q", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "<lexml") {
		t.Fatal("download did not serve built .tosc")
	}
}

func TestDownloadRejectsUnknownTraversalAndNonTOSC(t *testing.T) {
	root := t.TempDir()
	writeProject(t, root)
	server, err := New(Config{Roots: []string{root}, Version: "test", PublicURL: "https://example.test"})
	if err != nil {
		t.Fatal(err)
	}
	id, _ := server.registerOutput(filepath.Join(root, "project.tosc"))
	for _, path := range []string{
		"/downloads/nope/project.tosc",
		"/downloads/" + id + "/../project.tosc",
		"/downloads/" + id + "/project.txt",
	} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		server.HTTPHandler("", true).ServeHTTP(rec, req)
		if rec.Code == http.StatusOK {
			t.Fatalf("expected %s to fail", path)
		}
	}
}
