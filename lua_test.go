package tpaac

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLazyLuaBundlerResolvesImportsAndDeduplicates(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "project.jsonnet"), `
local t = import 'tpaac.libsonnet';
{
  a: t.luaScript('lua/a.lua'),
  b: t.luaScript("lua/b.lua"),
}
`)
	writeFile(t, filepath.Join(dir, "lua", "a.lua"), "---@import \"lib/osc\"\n---@import \"lib/osc\"\nfunction a() end\n")
	writeFile(t, filepath.Join(dir, "lua", "b.lua"), "---@import \"lib/osc\"\nfunction b() end\n")
	writeFile(t, filepath.Join(dir, "lua", "lib", "osc.lua"), "function sendControl() end\n")

	bundler := NewLuaBundler(dir)
	if _, err := LoadProjectJsonnet(filepath.Join(dir, "project.jsonnet"), bundler); err != nil {
		t.Fatalf("LoadProjectJsonnet returned error: %v", err)
	}
	bundle := bundler.Bundle()

	got := bundle.Scripts["a.lua"]
	if count := strings.Count(got, "-- [bundled: lib/osc]"); count != 1 {
		t.Fatalf("expected lib/osc to be bundled once, got %d in:\n%s", count, got)
	}
	if !strings.Contains(got, "function sendControl() end") || !strings.Contains(got, "function a() end") {
		t.Fatalf("bundled script missing expected content:\n%s", got)
	}
}

func TestLazyLuaBundlerReportsMissingScript(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "project.jsonnet"), `
local t = import 'tpaac.libsonnet';
{ a: t.luaScript('lua/missing.lua') }
`)

	_, err := LoadProjectJsonnet(filepath.Join(dir, "project.jsonnet"), NewLuaBundler(dir))
	if err == nil || !strings.Contains(err.Error(), "cannot bundle Lua") {
		t.Fatalf("expected missing lua/ directory error, got %v", err)
	}

	if err := os.Mkdir(filepath.Join(dir, "lua"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err = LoadProjectJsonnet(filepath.Join(dir, "project.jsonnet"), NewLuaBundler(dir))
	if err == nil || !strings.Contains(err.Error(), "cannot find luaScript") {
		t.Fatalf("expected missing script error, got %v", err)
	}
}

func TestLuaScriptAcceptsComposedJsonnetPath(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "project.jsonnet"), `
local t = import 'tpaac.libsonnet';
local scriptPath = 'lua/a.lua';
t.project(t.groupNode('root', t.frame(0, 0, 10, 10), {}, [
  t.buttonNode('button', t.frame(0, 0, 1, 1), { script: t.luaScript(scriptPath) }),
]))
`)
	writeFile(t, filepath.Join(dir, "lua", "a.lua"), "function a() end\n")

	bundler := NewLuaBundler(dir)
	if _, err := LoadProjectJsonnet(filepath.Join(dir, "project.jsonnet"), bundler); err != nil {
		t.Fatalf("LoadProjectJsonnet returned error: %v", err)
	}
	if _, ok := bundler.Bundle().Scripts["a.lua"]; !ok {
		t.Fatal("expected dynamic luaScript path to be bundled")
	}
}

func TestSharedScriptBundlesImportsAndRejectsNestedRequire(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "project.jsonnet"), `
local t = import 'tpaac.libsonnet';
local shared = t.sharedScript('shared-api', 'lua/shared/api.lua');
t.project(t.groupNode('root', t.frame(0, 0, 10, 10), {}, []), sharedScripts=[shared])
`)
	writeFile(t, filepath.Join(dir, "lua", "shared", "api.lua"), "---@import \"lib/osc\"\nfunction bang() return sendControl() end\n")
	writeFile(t, filepath.Join(dir, "lua", "lib", "osc.lua"), "function sendControl() end\n")

	bundler := NewLuaBundler(dir)
	if _, err := LoadProjectJsonnet(filepath.Join(dir, "project.jsonnet"), bundler); err != nil {
		t.Fatalf("LoadProjectJsonnet returned error: %v", err)
	}
	shared := bundler.Bundle().SharedScripts["shared-api"]
	if !strings.Contains(shared, "function sendControl() end") || !strings.Contains(shared, "function bang()") {
		t.Fatalf("shared script missing expected content:\n%s", shared)
	}
	if strings.Contains(shared, "---@import") {
		t.Fatalf("shared script retained build-time import:\n%s", shared)
	}

	writeFile(t, filepath.Join(dir, "lua", "shared", "api.lua"), "-- require('comment')\nlocal text = \"require('string')\"\nrequire('nested')\n")
	_, err := LoadProjectJsonnet(filepath.Join(dir, "project.jsonnet"), NewLuaBundler(dir))
	if err == nil || !strings.Contains(err.Error(), "cannot call require") {
		t.Fatalf("expected nested require validation error, got %v", err)
	}
}

func TestSharedScriptRejectsDuplicateNamesAndNonSharedPaths(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "lua", "shared", "one.lua"), "function one() end\n")
	writeFile(t, filepath.Join(dir, "lua", "two.lua"), "function two() end\n")

	writeFile(t, filepath.Join(dir, "duplicate.jsonnet"), `
local t = import 'tpaac.libsonnet';
local one = t.sharedScript('same', 'lua/shared/one.lua');
local two = t.sharedScript('same', 'lua/shared/one.lua');
t.project(t.groupNode('root', t.frame(0, 0, 10, 10), {}, []), sharedScripts=[one, two])
`)
	_, err := LoadProjectJsonnet(filepath.Join(dir, "duplicate.jsonnet"), NewLuaBundler(dir))
	if err == nil || !strings.Contains(err.Error(), "duplicate sharedScript name") {
		t.Fatalf("expected duplicate name error, got %v", err)
	}

	writeFile(t, filepath.Join(dir, "outside.jsonnet"), `
local t = import 'tpaac.libsonnet';
local shared = t.sharedScript('two', 'lua/two.lua');
t.project(t.groupNode('root', t.frame(0, 0, 10, 10), {}, []), sharedScripts=[shared])
`)
	_, err = LoadProjectJsonnet(filepath.Join(dir, "outside.jsonnet"), NewLuaBundler(dir))
	if err == nil || !strings.Contains(err.Error(), "lua/shared/*.lua") {
		t.Fatalf("expected shared path error, got %v", err)
	}
}

func TestSharedScriptRequireDetectorIgnoresCommentsAndStrings(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "project.jsonnet"), `
local t = import 'tpaac.libsonnet';
local shared = t.sharedScript('common', 'lua/shared/common.lua');
t.project(t.groupNode('root', t.frame(0, 0, 10, 10), {}, []), sharedScripts=[shared])
`)
	writeFile(t, filepath.Join(dir, "lua", "shared", "common.lua"), "-- require('comment')\n--[[ require('block-comment') ]]\nlocal text = \"require('string')\"\nfunction bang() end\n")
	if _, err := LoadProjectJsonnet(filepath.Join(dir, "project.jsonnet"), NewLuaBundler(dir)); err != nil {
		t.Fatalf("comment/string should not count as require: %v", err)
	}
}

func TestCommentedJsonnetImportDoesNotAffectLuaBundling(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "project.jsonnet"), `
local t = import 'tpaac.libsonnet';
// import 'missing.libsonnet'
t.project(t.groupNode('root', t.frame(0, 0, 10, 10), {}, []))
`)

	if _, err := Validate(filepath.Join(dir, "project.jsonnet")); err != nil {
		t.Fatalf("Validate returned error: %v", err)
	}
}

func TestNormalizeLuaScriptPathRejectsUnsafePath(t *testing.T) {
	if _, err := normalizeLuaScriptPath("../x.lua"); err == nil {
		t.Fatal("expected unsafe path to fail")
	}
	if _, err := normalizeLuaScriptPath("lua/button.lua"); err != nil {
		t.Fatalf("expected valid path to pass: %v", err)
	}
}

func writeFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
