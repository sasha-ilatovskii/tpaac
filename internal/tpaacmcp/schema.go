package tpaacmcp

import (
	"encoding/json"
	"fmt"
)

var nodeHelpers = []HelperInfo{
	{Name: "boxNode", Signature: "boxNode(name, frame, opts)", Description: "Create a TouchOSC BOX node. Controls/nodes are the primary TouchOSC structure."},
	{Name: "groupNode", Signature: "groupNode(name, frame, opts, children)", Description: "Create a TouchOSC GROUP node for layout and hierarchy. Controls/nodes are the primary TouchOSC structure."},
	{Name: "textNode", Signature: "textNode(name, frame, opts, textDefault)", Description: "Create a TouchOSC TEXT node."},
	{Name: "labelNode", Signature: "labelNode(name, frame, opts, textDefault)", Description: "Create a TouchOSC LABEL node."},
	{Name: "buttonNode", Signature: "buttonNode(name, frame, opts)", Description: "Create a TouchOSC BUTTON control node."},
	{Name: "encoderNode", Signature: "encoderNode(name, frame, opts)", Description: "Create a TouchOSC ENCODER control node."},
	{Name: "faderNode", Signature: "faderNode(name, frame, opts)", Description: "Create a TouchOSC FADER control node."},
	{Name: "xyNode", Signature: "xyNode(name, frame, opts)", Description: "Create a TouchOSC XY control node."},
	{Name: "radialNode", Signature: "radialNode(name, frame, opts)", Description: "Create a TouchOSC RADIAL control node."},
	{Name: "radarNode", Signature: "radarNode(name, frame, opts)", Description: "Create a TouchOSC RADAR control node."},
	{Name: "radioNode", Signature: "radioNode(name, frame, opts)", Description: "Create a TouchOSC RADIO control node."},
	{Name: "gridNode", Signature: "gridNode(name, frame, opts, children)", Description: "Create a TouchOSC GRID control node."},
	{Name: "pagerNode", Signature: "pagerNode(name, frame, opts, children)", Description: "Create a TouchOSC PAGER node for multi-page layouts."},
	{Name: "frame", Signature: "frame(x, y, w, h)", Description: "Create a TouchOSC frame object."},
	{Name: "color", Signature: "color(r, g, b, a)", Description: "Create a TouchOSC color object."},
	{Name: "luaScript", Signature: "luaScript(src)", Description: "Advanced extension point for bundling project-relative lua/*.lua custom logic; use TouchOSC messages for simple OSC/MIDI sends."},
	{Name: "sharedScript", Signature: "sharedScript(name, src)", Description: "Bundle lua/shared/*.lua as a named TouchOSC Shared Script. Attach it through t.project(..., sharedScripts=[...]) and load it from a control script with TouchOSC require(name)."},
}

var messageHelpers = []HelperInfo{
	{Name: "oscMsg", Signature: "oscMsg(opts)", Description: "Create a TouchOSC OSC message definition. Preferred mechanism for simple OSC/MIDI output."},
	{Name: "oscMessages", Signature: "oscMessages(msgs)", Description: "Wrap OSC message definitions for attaching to a node. Preferred mechanism for simple OSC/MIDI output."},
	{Name: "midiMsg", Signature: "midiMsg(opts)", Description: "Create a TouchOSC MIDI message definition. Preferred mechanism for simple MIDI output."},
	{Name: "midiMessages", Signature: "midiMessages(msgs)", Description: "Wrap MIDI message definitions for attaching to a node."},
	{Name: "midiValue", Signature: "midiValue(type, key='', scaleMin='0', scaleMax='127')", Description: "Create a TouchOSC MIDI value mapping entry."},
	{Name: "localMsg", Signature: "localMsg(opts)", Description: "Create a TouchOSC local message for UI feedback or internal routing."},
	{Name: "localMessages", Signature: "localMessages(msgs)", Description: "Wrap local message definitions for attaching to a node."},
	{Name: "messageBlock", Signature: "messageBlock(osc=[], midi=[], localMsgs=[])", Description: "Combine OSC, MIDI, and local message definitions."},
	{Name: "nodeMessages", Signature: "nodeMessages(osc=[], midi=[], localMsgs=[])", Description: "Attach combined OSC, MIDI, and local message definitions to a node."},
	{Name: "simplePath", Signature: "simplePath(path)", Description: "Use a constant OSC path."},
	{Name: "namedPath", Signature: "namedPath(suffix)", Description: "Build an OSC path from the node name plus a suffix."},
	{Name: "singleArg", Signature: "singleArg(entry)", Description: "Create a single OSC argument mapping."},
	{Name: "multiArgs", Signature: "multiArgs(entries)", Description: "Create multiple OSC argument mappings."},
	{Name: "constInt", Signature: "constInt(value)", Description: "Create a constant integer OSC argument."},
	{Name: "constFloat", Signature: "constFloat(value)", Description: "Create a constant float OSC argument."},
	{Name: "constStr", Signature: "constStr(value)", Description: "Create a constant string OSC argument."},
	{Name: "valInt", Signature: "valInt(valueName)", Description: "Map a TouchOSC value to an integer OSC argument."},
	{Name: "valFloat", Signature: "valFloat(valueName)", Description: "Map a TouchOSC value to a float OSC argument."},
	{Name: "propName", Signature: "propName()", Description: "Map the node name property into an OSC path or argument."},
	{Name: "touchTrigger", Signature: "touchTrigger()", Description: "Trigger a message from touch value changes."},
	{Name: "anyTrigger", Signature: "anyTrigger(varName)", Description: "Trigger a message from any change to one value."},
	{Name: "multiTrigger", Signature: "multiTrigger(vars)", Description: "Trigger a message from any change to several values."},
}

var optionKeys = []OptionInfo{
	{Key: "background", Types: []string{"all"}, Description: "Enable or disable node background rendering."},
	{Key: "color", Types: []string{"all"}, Description: "Node fill color."},
	{Key: "cornerRadius", Types: []string{"all"}, Description: "Rounded corner radius."},
	{Key: "grabFocus", Types: []string{"all"}, Description: "TouchOSC grab focus flag."},
	{Key: "pointerPriority", Types: []string{"all"}, Description: "Pointer selection priority (oldest or newest)."},
	{Key: "interactive", Types: []string{"all"}, Description: "Whether the control receives interaction."},
	{Key: "orientation", Types: []string{"all"}, Description: "Control orientation (north, east, south, or west)."},
	{Key: "outline", Types: []string{"all"}, Description: "Enable or disable outline rendering."},
	{Key: "outlineStyle", Types: []string{"all"}, Description: "Full, corners, or edges outline style."},
	{Key: "script", Types: []string{"all"}, Description: "Advanced embedded Lua hook, normally from t.luaScript, for behavior that messages cannot express."},
	{Key: "shape", Types: []string{"all"}, Description: "Rectangle, circle, triangle, diamond, pentagon, or hexagon shape."},
	{Key: "visible", Types: []string{"all"}, Description: "Initial visibility."},
	{Key: "font", Types: []string{"text", "label"}, Description: "Default or mono font."},
	{Key: "textAlignH", Types: []string{"text", "label"}, Description: "Horizontal text alignment."},
	{Key: "textAlignV", Types: []string{"text", "label"}, Description: "Vertical text alignment."},
	{Key: "textColor", Types: []string{"text", "label"}, Description: "Text color."},
	{Key: "textSize", Types: []string{"text", "label"}, Description: "Text size."},
	{Key: "textWrap", Types: []string{"text"}, Description: "Wrap TEXT content."},
	{Key: "buttonType", Types: []string{"button"}, Description: "Momentary, toggle-on-release, or toggle-on-press button type."},
	{Key: "press", Types: []string{"button"}, Description: "Emit press value changes."},
	{Key: "release", Types: []string{"button"}, Description: "Emit release value changes."},
	{Key: "centered", Types: []string{"fader", "radial"}, Description: "Center control response around the middle value."},
	{Key: "cursor", Types: []string{"encoder", "fader", "xy", "radar"}, Description: "Enable cursor display."},
	{Key: "cursorDisplay", Types: []string{"encoder", "fader", "xy", "radar"}, Description: "Always or active cursor display mode."},
	{Key: "grid", Types: []string{"encoder", "fader", "radial"}, Description: "Enable value grid."},
	{Key: "gridColor", Types: []string{"encoder", "fader", "xy", "radial", "radar"}, Description: "Grid line color."},
	{Key: "gridSteps", Types: []string{"encoder", "fader", "radial"}, Description: "Number of value grid steps."},
	{Key: "gridX", Types: []string{"xy", "radar", "grid"}, Description: "XY/RADAR grid flag or GRID column count."},
	{Key: "gridY", Types: []string{"xy", "radar", "grid"}, Description: "XY/RADAR grid flag or GRID row count."},
	{Key: "gridStepsX", Types: []string{"xy", "radar"}, Description: "Number of XY/RADAR grid X steps."},
	{Key: "gridStepsY", Types: []string{"xy", "radar"}, Description: "Number of XY/RADAR grid Y steps."},
	{Key: "response", Types: []string{"encoder", "fader", "xy", "radial"}, Description: "Absolute or relative response mode."},
	{Key: "responseFactor", Types: []string{"encoder", "fader", "xy", "radial"}, Description: "Response sensitivity factor."},
	{Key: "inverted", Types: []string{"radial"}, Description: "Invert RADIAL response."},
	{Key: "lines", Types: []string{"xy", "radar"}, Description: "Render XY/RADAR guide lines."},
	{Key: "linesDisplay", Types: []string{"xy", "radar"}, Description: "XY/RADAR guide-line display mode."},
	{Key: "lockX", Types: []string{"xy", "radar"}, Description: "Lock the X value."},
	{Key: "lockY", Types: []string{"xy", "radar"}, Description: "Lock the Y value."},
	{Key: "steps", Types: []string{"radio"}, Description: "Number of radio steps."},
	{Key: "radioType", Types: []string{"radio"}, Description: "Radio control type."},
	{Key: "exclusive", Types: []string{"grid"}, Description: "GRID exclusive selection flag."},
	{Key: "gridNaming", Types: []string{"grid"}, Description: "GRID child naming mode."},
	{Key: "gridOrder", Types: []string{"grid"}, Description: "GRID child ordering mode."},
	{Key: "gridStart", Types: []string{"grid"}, Description: "GRID start index."},
	{Key: "gridType", Types: []string{"grid"}, Description: "GRID type."},
	{Key: "tabLabels", Types: []string{"pager"}, Description: "Show PAGER tab labels."},
	{Key: "tabbar", Types: []string{"pager"}, Description: "Show PAGER tab bar."},
	{Key: "tabbarDoubleTap", Types: []string{"pager"}, Description: "PAGER double-tap tab behavior."},
	{Key: "tabbarSize", Types: []string{"pager"}, Description: "PAGER tab bar size."},
	{Key: "textSizeOff", Types: []string{"pager"}, Description: "Inactive PAGER tab text size."},
	{Key: "textSizeOn", Types: []string{"pager"}, Description: "Active PAGER tab text size."},
	{Key: "tabColorOff", Types: []string{"group"}, Description: "Inactive PAGER tab background color; set on a page GROUP."},
	{Key: "tabColorOn", Types: []string{"group"}, Description: "Active PAGER tab background color; set on a page GROUP."},
	{Key: "tabLabel", Types: []string{"group"}, Description: "PAGER tab label; set on a page GROUP."},
	{Key: "textColorOff", Types: []string{"group"}, Description: "Inactive PAGER tab text color; set on a page GROUP."},
	{Key: "textColorOn", Types: []string{"group"}, Description: "Active PAGER tab text color; set on a page GROUP."},
}

func nodeHelpersJSON() string {
	data, _ := json.MarshalIndent(map[string]any{"helpers": nodeHelpers}, "", "  ")
	return string(data)
}

func messageHelpersJSON() string {
	data, _ := json.MarshalIndent(map[string]any{"helpers": messageHelpers}, "", "  ")
	return string(data)
}

func optionKeysJSON() string {
	data, _ := json.MarshalIndent(map[string]any{"options": optionKeys}, "", "  ")
	return string(data)
}

type staticResource struct {
	Name        string
	URI         string
	Description string
	Text        func() string
	MIMEType    string
}

var docResources = []staticResource{
	{Name: "agent-guide", URI: "tpaac://docs/agent-guide", Description: "TPAAC agent guide.", Text: func() string { return agentGuide }, MIMEType: "text/markdown"},
	{Name: "editor", URI: "tpaac://docs/editor", Description: "TPAAC editor notes.", Text: func() string { return editorDoc }, MIMEType: "text/markdown"},
	{Name: "mcp", URI: "tpaac://docs/mcp", Description: "TPAAC MCP contract.", Text: func() string { return mcpDoc }, MIMEType: "text/markdown"},
}

var schemaResources = []staticResource{
	{Name: "node-helpers", URI: "tpaac://schema/node-helpers", Description: "TPAAC Jsonnet helper schema.", Text: nodeHelpersJSON, MIMEType: "application/json"},
	{Name: "message-helpers", URI: "tpaac://schema/message-helpers", Description: "TPAAC TouchOSC message helper schema.", Text: messageHelpersJSON, MIMEType: "application/json"},
	{Name: "option-keys", URI: "tpaac://schema/option-keys", Description: "Known TPAAC option keys.", Text: optionKeysJSON, MIMEType: "application/json"},
}

func resourceText(uri string) (string, string, error) {
	for _, resource := range append(docResources, schemaResources...) {
		if resource.URI == uri {
			return resource.Text(), resource.MIMEType, nil
		}
	}
	return "", "", fmt.Errorf("unknown resource %s", uri)
}

const agentGuide = `# TPAAC Agent Guide

TPAAC projects compile to TouchOSC layouts. A TouchOSC layout is primarily a node tree plus messages.

Work inside a TPAAC project folder containing project.jsonnet. Use project.jsonnet as the source of truth for the TouchOSC node tree, control options, and message definitions.

Start with Jsonnet node helpers such as t.groupNode, t.buttonNode, t.faderNode, and t.xyNode. Controls/nodes are the primary structure.

For simple OSC or MIDI output, use TouchOSC messages declared in Jsonnet with helpers such as t.oscMsg, t.midiMsg, t.nodeMessages, t.oscMessages, t.midiMessages, t.simplePath, t.namedPath, t.singleArg, t.multiArgs, t.valFloat, t.valInt, t.constInt, t.midiValue, and trigger helpers. Inspect tpaac_list_message_helpers before creating Lua for OSC/MIDI output. Attach messages by merging a node with t.nodeMessages(...), t.oscMessages([...]), t.midiMessages([...]), or by using lower-level t.makeNode(..., msgs=...) when necessary.

Use Lua scripts only for custom state, transformations, dynamic behavior, TouchOSC callbacks, or logic that messages cannot express. Avoid reading, copying, or creating lua/*.lua files unless the task needs this advanced behavior. Put entry Lua scripts in lua/, build-time helpers in lua/lib/, and TouchOSC Shared Scripts in lua/shared/. Reference entry scripts with t.luaScript("lua/name.lua"), shared scripts with t.sharedScript("name", "lua/shared/name.lua"), and build-time helpers with ---@import "lib/name". Pass shared scripts to t.project(..., sharedScripts=[...]) and call TouchOSC require("name") only from a control or root script. Shared Scripts cannot call require themselves.

Run validate after meaningful edits and build before handing back the .tosc file.`

const editorDoc = `# TPAAC Editor Notes

Use normal Jsonnet syntax support for project.jsonnet. Run tpaac validate project.jsonnet for compiler and Lua bundling feedback. Run tpaac build project.jsonnet to produce project.tosc.`

const mcpDoc = `# TPAAC MCP

The TPAAC MCP server exposes project-oriented tools for listing templates, initializing or opening projects, validating, building, summarizing, and reading or replacing Jsonnet/Lua project files. It never exposes arbitrary shell execution. Prefer the handle workflow: tpaac_init_project or tpaac_open_project returns projectId, then pass projectId to read, write, validate, and build tools. Start it with explicit roots, for example:

` + "`" + `tpaac mcp --root /path/to/workspace --templates-dir /path/to/tpaac/templates` + "`" + `
`
