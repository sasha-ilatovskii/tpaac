package tpaacmcp

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestTemplateListAndInitProject(t *testing.T) {
	root := t.TempDir()
	templates := t.TempDir()
	basic := filepath.Join(templates, "basic")
	if err := os.MkdirAll(filepath.Join(basic, "lua"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeProject(t, basic)

	server, err := New(Config{Roots: []string{root}, TemplatesDir: templates, Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	list, err := server.listTemplates()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0] != "basic" {
		t.Fatalf("unexpected templates: %v", list)
	}
	_, out, err := server.InitProject(context.Background(), nil, InitProjectInput{Name: "controller", Template: "basic"})
	if err != nil {
		t.Fatal(err)
	}
	if out.ProjectID == "" || out.ProjectPath != "controller" || out.ProjectFile != "project.jsonnet" {
		t.Fatalf("unexpected init result: %+v", out)
	}
	if len(out.Files) == 0 {
		t.Fatal("expected initialized files")
	}
	if _, _, err := server.initProject(filepath.Join(root, "controller"), "basic"); err == nil {
		t.Fatal("expected non-empty target to fail")
	}
}

func TestOpenProjectReturnsStableProjectID(t *testing.T) {
	root := t.TempDir()
	writeProject(t, root)
	server, err := New(Config{Roots: []string{root}, Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	_, first, err := server.OpenProject(context.Background(), nil, OpenProjectInput{Path: root})
	if err != nil {
		t.Fatal(err)
	}
	_, second, err := server.OpenProject(context.Background(), nil, OpenProjectInput{Path: filepath.Join(root, "project.jsonnet")})
	if err != nil {
		t.Fatal(err)
	}
	if first.ProjectID == "" || first.ProjectID != second.ProjectID {
		t.Fatalf("expected stable project ID, got %+v %+v", first, second)
	}
}

func TestProjectHandlersValidateBuildReadWrite(t *testing.T) {
	root := t.TempDir()
	writeProject(t, root)
	server, err := New(Config{Roots: []string{root}, Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	projectFile := filepath.Join(root, "project.jsonnet")

	_, opened, err := server.OpenProject(ctx, nil, OpenProjectInput{Path: root})
	if err != nil {
		t.Fatal(err)
	}

	if _, out, err := server.ValidateProject(ctx, nil, ValidateProjectInput{ProjectID: opened.ProjectID}); err != nil || !out.OK {
		t.Fatalf("validate = %+v, %v", out, err)
	}

	if _, out, err := server.WriteProjectFile(ctx, nil, WriteProjectFileInput{ProjectID: opened.ProjectID, Path: "lua/main.lua", Content: "function init() end\n"}); err != nil || out.BytesWritten == 0 {
		t.Fatalf("write = %+v, %v", out, err)
	}
	if _, out, err := server.ReadProjectFile(ctx, nil, ReadProjectFileInput{ProjectID: opened.ProjectID, Path: "lua/main.lua"}); err != nil || out.Content != "function init() end\n" {
		t.Fatalf("read = %+v, %v", out, err)
	}

	buildOut := filepath.Join(root, "dist", "controller.tosc")
	if _, out, err := server.BuildProject(ctx, nil, BuildProjectInput{ProjectID: opened.ProjectID, Out: "dist/controller.tosc"}); err != nil || !out.OK || out.TOSC != "dist/controller.tosc" {
		t.Fatalf("build = %+v, %v", out, err)
	}
	if _, err := os.Stat(buildOut); err != nil {
		t.Fatal(err)
	}

	if _, out, err := server.ReadProjectSummary(ctx, nil, ReadProjectSummaryInput{ProjectID: opened.ProjectID}); err != nil || out.ProjectFile != "project.jsonnet" || out.ProjectID != opened.ProjectID {
		t.Fatalf("summary = %+v, %v", out, err)
	}

	if _, out, err := server.ValidateProject(ctx, nil, ValidateProjectInput{ProjectFile: projectFile}); err != nil || !out.OK {
		t.Fatalf("compat validate = %+v, %v", out, err)
	}
}

func TestProjectSummaryListsSharedScripts(t *testing.T) {
	root := t.TempDir()
	writeProject(t, root)
	project := filepath.Join(root, "project.jsonnet")
	if err := os.WriteFile(project, []byte(`
local t = import 'tpaac.libsonnet';
local shared = t.sharedScript('common', 'lua/shared/common.lua');
t.project(t.groupNode('root', t.frame(0, 0, 10, 10), {}, []), sharedScripts=[shared])
`), 0o644); err != nil {
		t.Fatal(err)
	}

	server, err := New(Config{Roots: []string{root}, Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	_, out, err := server.ReadProjectSummary(context.Background(), nil, ReadProjectSummaryInput{Path: root})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.SharedScripts) != 1 || out.SharedScripts[0] != (SharedScriptInfo{Name: "common", Path: "lua/shared/common.lua"}) {
		t.Fatalf("shared scripts = %+v", out.SharedScripts)
	}
}

func TestSchemaHandlers(t *testing.T) {
	root := t.TempDir()
	server, err := New(Config{Roots: []string{root}, Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, out, err := server.ListRoots(context.Background(), nil, ListRootsInput{}); err != nil || len(out.Roots) != 1 || out.Roots[0] != resolvedRoot {
		t.Fatalf("roots = %+v, %v", out, err)
	}
	if _, out, err := server.ListNodeHelpers(context.Background(), nil, ListNodeHelpersInput{}); err != nil || len(out.Helpers) == 0 {
		t.Fatalf("helpers = %+v, %v", out, err)
	} else if !hasHelper(out.Helpers, "pagerNode") || !hasHelper(out.Helpers, "sharedScript") {
		t.Fatalf("expected pagerNode and sharedScript helpers in %+v", out.Helpers)
	}
	if _, out, err := server.ListMessageHelpers(context.Background(), nil, ListMessageHelpersInput{}); err != nil || len(out.Helpers) == 0 {
		t.Fatalf("message helpers = %+v, %v", out, err)
	} else if !hasHelper(out.Helpers, "midiMsg") || !hasHelper(out.Helpers, "nodeMessages") {
		t.Fatalf("expected MIDI message helpers in %+v", out.Helpers)
	}
	if _, out, err := server.ListOptionKeys(context.Background(), nil, ListOptionKeysInput{ControlType: "button"}); err != nil || len(out.Options) == 0 {
		t.Fatalf("options = %+v, %v", out, err)
	}
	if _, _, err := resourceText("tpaac://schema/message-helpers"); err != nil {
		t.Fatal(err)
	}
}

func hasHelper(helpers []HelperInfo, name string) bool {
	for _, helper := range helpers {
		if helper.Name == name {
			return true
		}
	}
	return false
}
