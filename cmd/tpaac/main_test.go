package main

import "testing"

func TestParseBuildArgs(t *testing.T) {
	got, err := parseBuildArgs([]string{"project.jsonnet", "--out", "dist/controller.tosc"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Target != "project.jsonnet" || got.Out != "dist/controller.tosc" {
		t.Fatalf("unexpected args: %+v", got)
	}
}

func TestParseBuildArgsRejectsUnknownOption(t *testing.T) {
	if _, err := parseBuildArgs([]string{"--wat"}); err == nil {
		t.Fatal("expected unknown option to fail")
	}
}

func TestParseMCPArgs(t *testing.T) {
	got, err := parseMCPArgs([]string{"--root", "/tmp/work", "--templates-dir", "/tmp/templates"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Roots) != 1 || got.Roots[0] != "/tmp/work" || got.TemplatesDir != "/tmp/templates" {
		t.Fatalf("unexpected args: %+v", got)
	}
}

func TestParseMCPArgsRequiresRoot(t *testing.T) {
	if _, err := parseMCPArgs([]string{"--templates-dir", "/tmp/templates"}); err == nil {
		t.Fatal("expected missing root to fail")
	}
}

func TestParseMCPHTTPArgs(t *testing.T) {
	got, err := parseMCPHTTPArgs([]string{
		"--addr", "127.0.0.1:9999",
		"--root", "/tmp/work",
		"--root=/tmp/other",
		"--templates-dir", "/tmp/templates",
		"--token", "secret",
		"--allow-tunnel",
		"--public-url", "https://example.test",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Addr != "127.0.0.1:9999" || got.Token != "secret" || got.TemplatesDir != "/tmp/templates" || got.PublicURL != "https://example.test" {
		t.Fatalf("unexpected args: %+v", got)
	}
	if !got.AllowTunnel {
		t.Fatal("expected allow tunnel")
	}
	if len(got.Roots) != 2 || got.Roots[0] != "/tmp/work" || got.Roots[1] != "/tmp/other" {
		t.Fatalf("unexpected roots: %+v", got.Roots)
	}
}

func TestParseMCPHTTPArgsDefaultAddr(t *testing.T) {
	got, err := parseMCPHTTPArgs([]string{"--root", "/tmp/work"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Addr != "127.0.0.1:8787" {
		t.Fatalf("unexpected default addr: %s", got.Addr)
	}
}

func TestParseMCPHTTPArgsRequiresRoot(t *testing.T) {
	if _, err := parseMCPHTTPArgs([]string{"--addr", "127.0.0.1:9999"}); err == nil {
		t.Fatal("expected missing root to fail")
	}
}
