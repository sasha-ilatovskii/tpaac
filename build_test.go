package tpaac

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestValidateAndBuildBasicTemplate(t *testing.T) {
	project := filepath.Join("templates", "basic", "project.jsonnet")

	if _, err := Validate(project); err != nil {
		t.Fatalf("Validate returned error: %v", err)
	}

	out := filepath.Join(t.TempDir(), "controller.tosc")
	result, err := Build(project, BuildOptions{Out: out})
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	if result.OutputPath == "" {
		t.Fatal("expected output path")
	}

	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	xml := string(data)
	for _, needle := range []string{
		`<?xml version="1.0" encoding="UTF-8"?>`,
		`<lexml version="5">`,
		`<property type="s"><key>name</key><value>pad</value></property>`,
		`<messages><osc>`,
		`<value>/pad</value>`,
		`<value>/fader-1</value>`,
		`<value>/toggle-1</value>`,
	} {
		if !strings.Contains(xml, needle) {
			t.Fatalf("built XML missing %q", needle)
		}
	}
	if strings.Contains(xml, `function onValueChanged(key)`) {
		t.Fatal("basic template should use TouchOSC messages instead of embedded Lua scripts")
	}
}

func TestValidateAndBuildShowcaseTemplate(t *testing.T) {
	project := filepath.Join("templates", "showcase", "project.jsonnet")

	if _, err := Validate(project); err != nil {
		t.Fatalf("Validate returned error: %v", err)
	}

	out := filepath.Join(t.TempDir(), "showcase.tosc")
	if _, err := Build(project, BuildOptions{Out: out}); err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, needle := range []string{
		`<lexml version="6">`,
		`<value>showcase</value>`,
		`<key>barDisplay</key><value>2</value>`,
		`<name>showcase_common</name>`,
	} {
		if !strings.Contains(string(data), needle) {
			t.Fatalf("built XML missing %q", needle)
		}
	}
}

func TestValidateAndBuildReturnEquivalentDocumentDiagnostics(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		wantErr string
	}{
		{
			name:    "non-object root",
			source:  `42`,
			wantErr: "invalid TouchOSC document at $: document root must be an object",
		},
		{
			name: "duplicate sibling name",
			source: `
local t = import 'tpaac.libsonnet';
t.project(t.groupNode('root', t.frame(0, 0, 100, 100), {}, [
  t.buttonNode('duplicate', t.frame(0, 0, 10, 10)),
  t.buttonNode('duplicate', t.frame(20, 0, 10, 10)),
]))
`,
			wantErr: "duplicate node name \"duplicate\"",
		},
		{
			name: "negative frame size",
			source: `
local t = import 'tpaac.libsonnet';
t.project(t.groupNode('root', t.frame(0, 0, 100, 100), {}, [
  t.buttonNode('bad-frame', t.frame(0, 0, -10, 10)),
]))
`,
			wantErr: "must be greater than zero",
		},
		{
			name: "invalid local message target",
			source: `
local t = import 'tpaac.libsonnet';
local msg = t.localMsg({
  type: 'VALUE', conversion: 'FLOAT', value: 'x',
  dstType: 'VALUE', dstVar: 'x', dstID: '00000000-0000-4000-8000-000000000000',
});
local button = t.buttonNode('source', t.frame(0, 0, 10, 10)) + t.localMessages([msg]);
t.project(t.groupNode('root', t.frame(0, 0, 100, 100), {}, [button]))
`,
			wantErr: "dstID: does not reference a node in this document",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			project := filepath.Join(dir, "project.jsonnet")
			writeFile(t, project, tt.source)
			out := filepath.Join(dir, "controller.tosc")
			writeFile(t, out, "known-good-output")

			_, validateErr := Validate(project)
			if validateErr == nil || !strings.Contains(validateErr.Error(), tt.wantErr) {
				t.Fatalf("Validate error = %v, want %q", validateErr, tt.wantErr)
			}
			_, buildErr := Build(project, BuildOptions{Out: out})
			if buildErr == nil || buildErr.Error() != validateErr.Error() {
				t.Fatalf("Build error = %v, want same diagnostic as Validate: %v", buildErr, validateErr)
			}
			data, err := os.ReadFile(out)
			if err != nil {
				t.Fatal(err)
			}
			if got := string(data); got != "known-good-output" {
				t.Fatalf("invalid build changed output: %q", got)
			}
		})
	}
}

func TestValidateAllowsOffCanvasNodeFrames(t *testing.T) {
	dir := t.TempDir()
	project := filepath.Join(dir, "project.jsonnet")
	writeFile(t, project, `
local t = import 'tpaac.libsonnet';
local hidden = t.textNode('hidden', t.frame(-60, -60, 50, 50), { visible: t.off() }, '');
t.project(t.groupNode('root', t.frame(0, 0, 100, 100), {}, [hidden]))
`)

	if _, err := Validate(project); err != nil {
		t.Fatalf("Validate rejected an off-canvas node: %v", err)
	}
}

func TestValidateAndBuildSimpleMk2Template(t *testing.T) {
	project := filepath.Join("templates", "simple-mk2", "project.jsonnet")

	if _, err := Validate(project); err != nil {
		t.Fatalf("Validate returned error: %v", err)
	}

	out := filepath.Join(t.TempDir(), "simple-mk2.tosc")
	result, err := Build(project, BuildOptions{Out: out})
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	if result.OutputPath == "" {
		t.Fatal("expected output path")
	}

	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	xml := string(data)
	for _, needle := range []string{
		`type="PAGER"`,
		`<midi>`,
		`<type>CONTROLCHANGE</type>`,
		`<type>NOTE_ON</type>`,
		`<type>PROGRAMCHANGE</type>`,
		`<osc>`,
		`<local>`,
		`<dstID>10000000-0000-4000-8000-000000000001</dstID>`,
		`<value>function onValueChanged()`,
		`self.parent.children.multitoggle.children`,
		`<value>buttonReset</value>`,
	} {
		if !strings.Contains(xml, needle) {
			t.Fatalf("built XML missing %q", needle)
		}
	}
}

func TestValidateAndBuildLayoutShowcase(t *testing.T) {
	project := filepath.Join("templates", "layout-showcase", "project.jsonnet")

	if _, err := Validate(project); err != nil {
		t.Fatalf("Validate returned error: %v", err)
	}

	out := filepath.Join(t.TempDir(), "layout-showcase.tosc")
	if _, err := Build(project, BuildOptions{Out: out}); err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	xml := string(data)
	for _, needle := range []string{
		`<value>layout_showcase</value>`,
		`<value>card_0_heading</value>`,
		`<default>TEXT GUARD</default>`,
		`<key>textWrap</key><value>1</value>`,
	} {
		if !strings.Contains(xml, needle) {
			t.Fatalf("built XML missing %q", needle)
		}
	}
}

func TestValidateAndBuildPropertiesShowcase(t *testing.T) {
	project := filepath.Join("templates", "properties-showcase", "project.jsonnet")

	if _, err := Validate(project); err != nil {
		t.Fatalf("Validate returned error: %v", err)
	}

	out := filepath.Join(t.TempDir(), "properties-showcase.tosc")
	if _, err := Build(project, BuildOptions{Out: out}); err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	xml := string(data)
	for _, needle := range []string{
		`<value>properties_showcase</value>`,
		`<value>common_note</value>`,
		`<value>xy_guides</value>`,
		`<key>tabbarDoubleTap</key><value>1</value>`,
	} {
		if !strings.Contains(xml, needle) {
			t.Fatalf("built XML missing %q", needle)
		}
	}
}

func TestValidateAndBuildLayoutEngineDemo(t *testing.T) {
	project := filepath.Join("templates", "layout-engine-demo", "project.jsonnet")

	if _, err := Validate(project); err != nil {
		t.Fatalf("Validate returned error: %v", err)
	}

	out := filepath.Join(t.TempDir(), "layout-engine-demo.tosc")
	if _, err := Build(project, BuildOptions{Out: out}); err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	xml := string(data)
	for _, needle := range []string{
		`<value>nova_mixer</value>`,
		`<value>pad_12</value>`,
		`<value>channel_5</value>`,
		`<value>/nova/mix/5</value>`,
	} {
		if !strings.Contains(xml, needle) {
			t.Fatalf("built XML missing %q", needle)
		}
	}
}

func TestShapeAndOutlineStyleHelpersRenderTouchOSCValues(t *testing.T) {
	dir := t.TempDir()
	project := filepath.Join(dir, "project.jsonnet")
	writeFile(t, project, `
local t = import 'tpaac.libsonnet';
local shapes = [t.rect(), t.circle(), t.triangle(), t.diamond(), t.pentagon(), t.hexagon()];
local outlines = [t.outlineFull(), t.outlineCorners(), t.outlineEdges()];
local nodes = [
  t.buttonNode('shape-%d' % [i], t.frame(i * 10, 0, 10, 10), {
    outline: t.on(),
    outlineStyle: outlines[std.mod(i, 3)],
    shape: shapes[i],
  })
  for i in std.range(0, 5)
];
t.project(t.groupNode('root', t.frame(0, 0, 60, 10), {}, nodes))
`)

	out := filepath.Join(dir, "shapes.tosc")
	if _, err := Build(project, BuildOptions{Out: out}); err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	xml := string(data)
	for _, shape := range []string{"1", "2", "3", "4", "5", "6"} {
		needle := `<key>shape</key><value>` + shape + `</value>`
		if !strings.Contains(xml, needle) {
			t.Fatalf("built XML missing shape value %q", shape)
		}
	}
	for i, style := range []string{"0", "1", "2", "0", "1", "2"} {
		name := `<key>name</key><value>shape-` + strconv.Itoa(i) + `</value>`
		start := strings.Index(xml, name)
		if start == -1 {
			t.Fatalf("built XML missing node %q", name)
		}
		node := xml[start:]
		end := strings.Index(node, `</node>`)
		if end == -1 {
			t.Fatalf("built XML has no closing node after %q", name)
		}
		needle := `<key>outlineStyle</key><value>` + style + `</value>`
		if !strings.Contains(node[:end], needle) {
			t.Fatalf("node shape-%d missing outline style value %q", i, style)
		}
	}
}

func TestPagerPageTabOptionsRender(t *testing.T) {
	dir := t.TempDir()
	project := filepath.Join(dir, "project.jsonnet")
	writeFile(t, project, `
local t = import 'tpaac.libsonnet';
local page = t.groupNode('page', t.frame(0, 20, 100, 80), {
  tabColorOff: t.color('0.1', '0.2', '0.3', '1'),
  tabColorOn: t.color('0.4', '0.5', '0.6', '1'),
  tabLabel: 'Custom tab',
  textColorOff: t.color('0.7', '0.8', '0.9', '1'),
  textColorOn: t.color('1', '1', '1', '1'),
});
local pager = t.pagerNode('pager', t.frame(0, 0, 100, 100), { tabLabels: t.on(), tabbar: t.on() }, [page]);
t.project(t.groupNode('root', t.frame(0, 0, 100, 100), {}, [pager]))
`)

	out := filepath.Join(dir, "tabs.tosc")
	if _, err := Build(project, BuildOptions{Out: out}); err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	xml := string(data)
	for _, needle := range []string{
		`<key>tabColorOff</key><value><r>0.1</r><g>0.2</g><b>0.3</b><a>1</a></value>`,
		`<key>tabColorOn</key><value><r>0.4</r><g>0.5</g><b>0.6</b><a>1</a></value>`,
		`<key>tabLabel</key><value>Custom tab</value>`,
		`<key>textColorOff</key><value><r>0.7</r><g>0.8</g><b>0.9</b><a>1</a></value>`,
		`<key>textColorOn</key><value><r>1</r><g>1</g><b>1</b><a>1</a></value>`,
	} {
		if !strings.Contains(xml, needle) {
			t.Fatalf("built XML missing %q", needle)
		}
	}
}

func TestAdvancedControlPropertyHelpersRender(t *testing.T) {
	dir := t.TempDir()
	project := filepath.Join(dir, "project.jsonnet")
	writeFile(t, project, `
local t = import 'tpaac.libsonnet';
local text = t.textNode('text', t.frame(0, 0, 10, 10), { textWrap: t.on(), pointerPriority: t.pointerNewest() }, 'wrapped');
local radial = t.radialNode('radial', t.frame(10, 0, 10, 10), { inverted: t.on(), centered: t.on(), grid: t.on(), gridSteps: '7' });
local radar = t.radarNode('radar', t.frame(20, 0, 10, 10), { cursor: t.on(), lines: t.on(), gridX: t.on(), gridY: t.on(), gridStepsX: '3', gridStepsY: '5' });
local toggle = t.buttonNode('toggle', t.frame(30, 0, 10, 10), { buttonType: t.btnTogglePress() });
t.project(t.groupNode('root', t.frame(0, 0, 40, 10), {}, [text, radial, radar, toggle]))
`)

	out := filepath.Join(dir, "advanced.tosc")
	if _, err := Build(project, BuildOptions{Out: out}); err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	xml := string(data)
	for _, needle := range []string{
		`type="RADIAL"`, `type="RADAR"`, `<key>textWrap</key><value>1</value>`,
		`<key>pointerPriority</key><value>1</value>`, `<key>inverted</key><value>1</value>`,
		`<key>lines</key><value>1</value>`, `<key>buttonType</key><value>2</value>`,
	} {
		if !strings.Contains(xml, needle) {
			t.Fatalf("built XML missing %q", needle)
		}
	}
}

func TestBuildRendersSharedScriptsAtLayoutRoot(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "project.jsonnet"), `
local t = import 'tpaac.libsonnet';
local shared = t.sharedScript('script1', 'lua/shared/script1.lua');
local button = t.buttonNode('button', t.frame(0, 0, 1, 1), {
  script: t.luaScript('lua/button.lua'),
});
t.project(t.groupNode('root', t.frame(0, 0, 10, 10), {}, [button]), sharedScripts=[shared])
`)
	writeFile(t, filepath.Join(dir, "lua", "shared", "script1.lua"), "T = 100\nfunction bang() print(T) end\n")
	writeFile(t, filepath.Join(dir, "lua", "button.lua"), "require('script1')\nbang()\n")

	out := filepath.Join(dir, "controller.tosc")
	result, err := Build(filepath.Join(dir, "project.jsonnet"), BuildOptions{Out: out})
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	if !strings.Contains(result.BundleMessage, "1 referenced Lua script(s) and 1 Shared Script(s)") {
		t.Fatalf("unexpected bundle message: %s", result.BundleMessage)
	}

	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	xml := string(data)
	for _, needle := range []string{
		`<lexml version="6"><node`,
		`type="GROUP"><includes><include><name>script1</name><source>T = 100`,
		`function bang() print(T) end`,
		`</source></include></includes><properties>`,
		`<value>require('script1')`,
	} {
		if !strings.Contains(xml, needle) {
			t.Fatalf("built XML missing %q:\n%s", needle, xml)
		}
	}
}

func TestBuildIsReproducible(t *testing.T) {
	project := filepath.Join("templates", "basic", "project.jsonnet")
	dir := t.TempDir()
	firstOut := filepath.Join(dir, "first.tosc")
	secondOut := filepath.Join(dir, "second.tosc")

	if _, err := Build(project, BuildOptions{Out: firstOut}); err != nil {
		t.Fatalf("first Build returned error: %v", err)
	}
	if _, err := Build(project, BuildOptions{Out: secondOut}); err != nil {
		t.Fatalf("second Build returned error: %v", err)
	}

	first, err := os.ReadFile(firstOut)
	if err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(secondOut)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatal("expected repeated builds to produce identical XML")
	}
}

func TestDirectoryTargetResolvesProjectJsonnet(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "project.jsonnet"), `
local t = import 'tpaac.libsonnet';
t.project(t.groupNode('root', t.frame(0, 0, 10, 10), {}, []))
`)

	if _, err := Validate(dir); err != nil {
		t.Fatalf("Validate directory target returned error: %v", err)
	}
	result, err := Build(dir, BuildOptions{})
	if err != nil {
		t.Fatalf("Build directory target returned error: %v", err)
	}
	if result.OutputPath == "" {
		t.Fatal("expected output path")
	}
	if _, err := os.Stat(filepath.Join(dir, "project.tosc")); err != nil {
		t.Fatalf("expected default directory build output: %v", err)
	}
}

func TestDirectoryTargetWithoutProjectJsonnetFailsClearly(t *testing.T) {
	_, err := Validate(t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "no project.jsonnet found") {
		t.Fatalf("expected missing project.jsonnet error, got %v", err)
	}
}

func TestResolveProjectFileRejectsNonJsonnet(t *testing.T) {
	if _, err := resolveProjectFile("project.ys"); err == nil || !strings.Contains(err.Error(), "expected a .jsonnet file") {
		t.Fatalf("expected extension error, got %v", err)
	}
}
