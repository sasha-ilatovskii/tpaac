# TPAAC Agent Guide

This document explains how AI agents should build TouchOSC projects with TPAAC.

TPAAC is a Go CLI for generating `.tosc` files from Jsonnet and Lua. It is intentionally generic: do not assume oscgard, norns, monome, serialosc, grid, or arc modules exist unless the user explicitly adds them to their own project.

## Agent Contract

When asked to create or edit a TPAAC project, an agent should:

1. Work inside a TPAAC project folder containing `project.jsonnet`.
2. Use `project.jsonnet` as the source of truth for the TouchOSC node tree, control options, and messages.
3. For simple OSC/MIDI sends, prefer TouchOSC messages in `project.jsonnet` over Lua.
4. Put TouchOSC Lua scripts in `lua/` only when the task needs custom state, transformations, dynamic behavior, callbacks, or logic that messages cannot express.
5. Put reusable build-time Lua helpers in `lua/lib/` and import them with `---@import "lib/name"` only when Lua scripts are needed. Put named TouchOSC Shared Scripts in `lua/shared/` when multiple control/root scripts need the same logic.
6. Run `tpaac validate` after every meaningful project edit.
7. Run `tpaac build` before handing the result back to the user.
8. Treat generated `.tosc` files and any explicit `--out` directory as generated output.

Do not edit generated files unless debugging compiler output.

## Commands

From the TPAAC package root:

```sh
go run ./cmd/tpaac validate ./templates/basic/project.jsonnet
go run ./cmd/tpaac build ./templates/basic/project.jsonnet
```

From inside a generated project, if `tpaac` is installed on PATH:

```sh
tpaac validate project.jsonnet
tpaac validate .
tpaac build project.jsonnet
tpaac build .
tpaac build project.jsonnet --out dist/controller.tosc
```

## Project Anatomy

```txt
project.jsonnet          # Jsonnet TouchOSC source
lua/                     # optional Lua scripts referenced with t.luaScript
  lib/                   # optional Lua helper modules for bundling
  shared/                # optional named TouchOSC Shared Scripts
project.tosc             # generated TouchOSC file, do not edit
```

Project files should load TPAAC helpers like this. The CLI resolves this import from the embedded library in the binary.

```jsonnet
local t = import 'tpaac.libsonnet';
```

## Build Pipeline

```txt
project.jsonnet                              -> go-jsonnet -> JSON in memory
optional t.luaScript/t.sharedScript refs     -> bundle Lua imports in memory
project object                               -> in-process XML -> <input-name>.tosc
```

TouchOSC messages are the preferred way to send fixed OSC/MIDI from controls. `t.luaScript("lua/name.lua")` is an advanced extension point for bundling and embedding Lua into a TouchOSC node when messages are insufficient. `t.sharedScript("name", "lua/shared/name.lua")` packages a named TouchOSC Shared Script once at the layout root. Paths can be composed with Jsonnet expressions as long as they resolve to project-relative `lua/*.lua` strings.

## Jsonnet Pattern

A minimal project looks like this:

```jsonnet
local t = import 'tpaac.libsonnet';

local rootOpts = {
  background: t.on(),
  color: t.color('0.05', '0.06', '0.065', '1'),
};

local buttonOpts = {
  background: t.on(),
  color: t.color('0.15', '0.72', '0.95', '1'),
  interactive: t.on(),
  grabFocus: t.on(),
  buttonType: t.btnToggle(),
};

local button = t.buttonNode('button-1', t.frame(40, 40, 80, 80), buttonOpts) + t.oscMessages([
  t.oscMsg({
    send: '1',
    path: t.simplePath('/button-1'),
    arguments: t.singleArg(t.valFloat('x')),
    triggers: t.anyTrigger('x'),
  }),
]);
local root = t.groupNode('root', t.frame(0, 0, 960, 540), rootOpts, [button]);

t.project(root)
```

Prefer small named option objects (`buttonOpts`, `faderOpts`, `labelOpts`) over huge inline objects when generating many controls.

## Message Pattern

Use messages for direct OSC/MIDI output before reaching for Lua.

```jsonnet
local fader = t.faderNode('volume', t.frame(40, 40, 60, 240), {
  background: t.on(),
  interactive: t.on(),
  grabFocus: t.on(),
  orientation: t.vertical(),
}) + t.oscMessages([
  t.oscMsg({
    send: '1',
    path: t.simplePath('/volume'),
    arguments: t.singleArg(t.valFloat('x')),
    triggers: t.anyTrigger('x'),
  }),
]);
```

Useful message helpers:

```txt
oscMsg(opts)
oscMessages(msgs)
midiMsg(opts)
midiMessages(msgs)
midiValue(type, key='', scaleMin='0', scaleMax='127')
localMsg(opts)
localMessages(msgs)
messageBlock(osc=[], midi=[], localMsgs=[])
nodeMessages(osc=[], midi=[], localMsgs=[])
simplePath(path)
namedPath(suffix)
singleArg(entry)
multiArgs(entries)
constInt(value)
constFloat(value)
constStr(value)
valInt(valueName)
valFloat(valueName)
propName()
touchTrigger()
anyTrigger(varName)
multiTrigger(vars)
```

## Node Helpers

Use these helpers from the embedded TPAAC library:

```txt
boxNode(name, frame, opts)
groupNode(name, frame, opts, children)
textNode(name, frame, opts, textDefault)
labelNode(name, frame, opts, textDefault)
buttonNode(name, frame, opts)
encoderNode(name, frame, opts)
faderNode(name, frame, opts)
xyNode(name, frame, opts)
radialNode(name, frame, opts)
radarNode(name, frame, opts)
radioNode(name, frame, opts)
gridNode(name, frame, opts, children)
pagerNode(name, frame, opts, children)
sharedScript(name, src)
```

Utility helpers:

```txt
frame(x, y, w, h)
layout.inset(frame, edges), layout.takeTop(frame, height, gap=0)
layout.takeLeft(frame, width, gap=0), layout.row(frame, weights, gap=0)
layout.column(frame, weights, gap=0), layout.grid(frame, columns, rows, gapX=0, gapY=gapX)
color(r, g, b, a)
on()
off()
rect()
circle()
triangle()
diamond()
pentagon()
hexagon()
outlineFull()
outlineCorners()
outlineEdges()
horizontal()
vertical()
orientNorth()
orientEast()
orientSouth()
orientWest()
pointerOldest()
pointerNewest()
btnMomentary()
btnToggle()
btnToggleRelease()
btnTogglePress()
radioSelect()
radioMeter()
alignLeft()
alignCenter()
alignRight()
alignTop()
alignMiddle()
alignBottom()
```

## Build-time Layout

For a fixed TouchOSC canvas, prefer `local l = t.layout` over manually adding related coordinates. It resolves to normal numeric frames during Jsonnet evaluation, before XML generation:

```jsonnet
local l = t.layout;
local content = l.inset(l.frame(0, 0, 1280, 800), l.pad(40));
local rows = l.column(content, [1, 2], 20);
local controls = l.row(rows[0], [1, 1, 1], 16);
```

`row`, `column`, `grid`, and `text` are resolved by TPAAC's build-time pure-Go CSS layout engine; `inset` and the fixed splits remain lightweight Jsonnet frame composition. For user-facing copy, use `l.text(frame, copy, { fontSize: 18, maxLines: 3, wrap: true })` and wrap it with `l.assertFits(..., 'control_copy')`. The engine handles line breaking, but its default metrics are not TouchOSC's renderer, so still visually inspect final typography. See `templates/layout-showcase` for a complete project.

## Advanced Lua Script Pattern

Use Lua when the project needs custom state, transformations, dynamic behavior, TouchOSC callbacks, or logic that messages cannot express. Control scripts live in `lua/` and must be referenced from `project.jsonnet` with `t.luaScript`.

```lua
---@import "lib/osc"

function onValueChanged(key)
  if key == "x" then
    sendControl(self.name, self.values.x)
  end
end
```

Shared helpers live in `lua/lib/`. The bundler recursively inlines imports in memory. Do not use Lua's native module loader; TouchOSC node scripts are otherwise embedded as isolated scripts.

## TouchOSC Shared Scripts

Use a Shared Script for common advanced logic used by more than one control or by the document root. This requires TouchOSC 1.5.1 build 255 or later.

```jsonnet
local common = t.sharedScript('common', 'lua/shared/common.lua');

local button = t.buttonNode('button', t.frame(40, 40, 80, 80), {
  interactive: t.on(),
  script: t.luaScript('lua/button.lua'),
});

t.project(root, sharedScripts=[common])
```

`lua/button.lua` may include it using TouchOSC's native `require`:

```lua
require('common')
bang()
```

`lua/shared/common.lua` is an independent TouchOSC chunk. It cannot access local variables/functions from the control script and it cannot call `require` to include another Shared Script. Anything global in the control script is shared. `---@import "lib/name"` remains a TPAAC build-time directive and may be used in a Shared Script; it is not TouchOSC `require`.

Do not use Lua's native module loader. The `require` above is TouchOSC-specific and is valid only in a control/root script, never inside `lua/shared/*.lua`.

## Validation Checklist

Before finishing a task:

1. Confirm `project.jsonnet` exists.
2. For simple OSC/MIDI sends, prefer messages over Lua.
3. If Lua is used, confirm all control scripts use `t.luaScript("lua/...lua")` and all Shared Scripts use `t.sharedScript("name", "lua/shared/...lua")` with project-relative paths.
4. If Lua imports are used, confirm all `---@import` paths resolve to `lua/lib/*.lua`; confirm Shared Scripts do not call `require`.
5. Run `tpaac validate <project.jsonnet>`.
6. Run `tpaac build <project.jsonnet>`.
7. Report the final `.tosc` path.

## Common Failure Modes

Missing Lua script:

Create the source file in `lua/`, reference it with `t.luaScript("lua/name.lua")`, then run validate/build.

Unresolved Lua import:

For `---@import "lib/osc"`, create `lua/lib/osc.lua`.

Shared Script cannot be found:

Create `lua/shared/name.lua`, register it with `t.sharedScript('name', 'lua/shared/name.lua')`, add it to `t.project(..., sharedScripts=[...])`, and call `require('name')` from a control or root script.

Jsonnet syntax issues:

Use ordinary Jsonnet object and array syntax.
