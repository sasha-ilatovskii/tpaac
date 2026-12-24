package tpaacmcp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPathGuardAllowsRootPaths(t *testing.T) {
	root := t.TempDir()
	writeProject(t, root)
	guard, err := newPathGuard([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	got, err := guard.projectFile(root)
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Join(root, "project.jsonnet") {
		t.Fatalf("unexpected project file: %s", got)
	}
}

func TestPathGuardRejectsEscapingPath(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	writeProject(t, outside)
	guard, err := newPathGuard([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	_, err = guard.projectFile(filepath.Join(root, "..", filepath.Base(outside), "project.jsonnet"))
	if err == nil || !strings.Contains(err.Error(), "outside allowed roots") {
		t.Fatalf("expected outside root error, got %v", err)
	}
}

func TestPathGuardRejectsSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	writeProject(t, outside)
	if err := os.Symlink(outside, filepath.Join(root, "linked")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	guard, err := newPathGuard([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	_, err = guard.projectFile(filepath.Join(root, "linked", "project.jsonnet"))
	if err == nil || !strings.Contains(err.Error(), "outside allowed roots") {
		t.Fatalf("expected symlink escape error, got %v", err)
	}
}

func TestProjectRelativeRejectsUnsafeWrites(t *testing.T) {
	root := t.TempDir()
	writeProject(t, root)
	guard, err := newPathGuard([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"../x.lua", "/tmp/x.lua", "project.tosc", "notes.md"} {
		if _, err := guard.projectRelative(root, rel, true); err == nil {
			t.Fatalf("expected %s to be rejected", rel)
		}
	}
	if _, err := guard.projectRelative(root, "lua/main.lua", true); err != nil {
		t.Fatalf("expected lua path to be allowed: %v", err)
	}
}

func writeProject(t *testing.T, dir string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "project.jsonnet"), []byte("local t = import 'tpaac.libsonnet'; t.project(t.groupNode('root', t.frame(), {}, []))\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}
