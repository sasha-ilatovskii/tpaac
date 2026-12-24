# TPAAC

[![CI](https://github.com/sasha-ilatovskii/tpaac/actions/workflows/ci.yml/badge.svg)](https://github.com/sasha-ilatovskii/tpaac/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](./LICENSE)
[![Sponsor](https://img.shields.io/badge/sponsor-GitHub-EA4AAA?logo=githubsponsors)](https://github.com/sponsors/sasha-ilatovskii)

TPAAC is a declarative TouchOSC project builder: TouchOSC as code.

It starts from Jsonnet source files describing TouchOSC nodes and messages, optionally bundles Lua control and Shared Scripts for advanced behavior, then exports a ready-to-import `.tosc` file.

This package is intentionally generic. It does not ship oscgard modules, norns glue, monome grid code, or serialosc device emulation.

TPAAC is an independent open-source project. It is not affiliated with or
endorsed by Hexler Limited.

## Install

Download a binary for macOS, Linux, or Windows from
[GitHub Releases](https://github.com/sasha-ilatovskii/tpaac/releases), unpack it,
and put `tpaac` on your `PATH`.

Go users can install the latest release directly:

```sh
go install github.com/sasha-ilatovskii/tpaac/cmd/tpaac@latest
```

TPAAC requires TouchOSC only to open and run the generated `.tosc` document;
the compiler itself is a standalone binary.

## Quick start

Clone the repository and copy the stable starter project:

```sh
git clone https://github.com/sasha-ilatovskii/tpaac.git
cp -R tpaac/templates/basic my-controller
tpaac validate ./my-controller
tpaac build ./my-controller --out ./my-controller/dist/controller.tosc
```

Open `my-controller/dist/controller.tosc` in TouchOSC. Edit
`my-controller/project.jsonnet` and rebuild to make changes.

## Commands

```sh
tpaac build ./my-controller/project.jsonnet
tpaac build ./my-controller
tpaac build ./my-controller/project.jsonnet --out ./my-controller/dist/controller.tosc
tpaac validate ./my-controller/project.jsonnet
tpaac validate ./my-controller
tpaac build ./templates/simple-mk2/project.jsonnet
tpaac mcp --root ./my-workspace --templates-dir ./templates
tpaac mcp-http --addr 127.0.0.1:8787 --root ./my-workspace --templates-dir ./templates --token "$TPAAC_MCP_TOKEN"
tpaac version
```

## Project Shape

```txt
project.jsonnet
lua/                     # optional advanced TouchOSC scripts
  lib/                   # optional bundled Lua helpers
  shared/                # optional named TouchOSC Shared Scripts
project.tosc
```

At build time TPAAC loads its embedded Jsonnet helpers, bundles Lua files referenced with `t.luaScript("lua/name.lua")` and `t.sharedScript("name", "lua/shared/name.lua")` in memory, evaluates the input `.jsonnet` file in memory, converts the resulting object to TouchOSC XML in process, and writes `<input-name>.tosc` next to the input file. Directory targets resolve to `project.jsonnet`. Use `--out <file.tosc>` to write somewhere else.

`tpaac validate` executes the same compilation and TouchOSC-document preflight
as `build`, but does not write a file. Failures identify the generated document
path—for example `lexml.node.children.node[2].properties.property[4].value`—so
projects and agents can act on the offending node.

Node IDs are assigned deterministically during XML generation unless a project explicitly supplies `+@ID`, so repeated builds of unchanged source produce stable output.

## Jsonnet Pattern

```jsonnet
local t = import 'tpaac.libsonnet';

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
local root = t.groupNode('root', t.frame(0, 0, 960, 540), {
  background: t.on(),
  color: t.color('0.05', '0.06', '0.065', '1'),
}, [button]);

t.project(root)
```

For direct OSC or MIDI routing, prefer TouchOSC messages like the example above. Use Lua via `t.luaScript("lua/name.lua")` only for custom state, transformations, dynamic behavior, callbacks, or logic that messages cannot express.

## Build-time layout

`t.layout` provides deterministic fixed-canvas layout helpers: insets, fixed header/sidebar splits, weighted rows/columns, grids, and a text-fit guard. `row`, `column`, `grid`, and `text` are calculated at build time by the pure-Go [SCKelemen/layout](https://github.com/SCKelemen/layout) engine; they resolve to ordinary `t.frame` objects before XML generation and add no TouchOSC runtime dependency. See [the layout showcase](./templates/layout-showcase/README.md) for the API, or [NOVA MIXER](./templates/layout-engine-demo/README.md) for a complete interactive demo.

## Shared Scripts

Use a Shared Script when several TouchOSC control or root scripts need the same advanced Lua code. Shared Scripts require TouchOSC 1.5.1 build 255 or newer.

```jsonnet
local t = import 'tpaac.libsonnet';

local common = t.sharedScript('common', 'lua/shared/common.lua');
local button = t.buttonNode('button', t.frame(40, 40, 80, 80), {
  interactive: t.on(),
  script: t.luaScript('lua/button.lua'),
});

t.project(
  t.groupNode('root', t.frame(0, 0, 320, 240), {}, [button]),
  sharedScripts=[common],
)
```

`lua/button.lua` loads it through TouchOSC's native function, not Lua's module system:

```lua
require('common')
bang()
```

`lua/shared/common.lua` can use TPAAC build-time `---@import "lib/name"` helpers, but it cannot call `require` itself. Shared Scripts are compiled independently: they cannot see local variables/functions of the importing script, while globals are shared. TPAAC emits XML layout version 6 only when `sharedScripts` is non-empty; existing projects stay on version 5.

## Editor Support

Editor support is intentionally light while the Jsonnet v2 surface settles. Jsonnet syntax support plus `tpaac validate` gives the first useful feedback loop.

## Agent Support

[AGENTS.md](./AGENTS.md) describes how AI agents should create and edit TPAAC projects. It covers project anatomy, Jsonnet node/message patterns, optional Lua bundling, validation, common mistakes, and the MCP surface.

TPAAC also ships a local stdio MCP server for agents:

```sh
tpaac mcp --root /path/to/workspace --templates-dir /path/to/tpaac/templates
```

TPAAC can also serve Streamable HTTP MCP for ChatGPT/custom connector testing:

```sh
tpaac mcp-http --addr 127.0.0.1:8787 --root /path/to/workspace --templates-dir /path/to/tpaac/templates --token "$TPAAC_MCP_TOKEN"
```

The HTTP MCP endpoint is `/mcp`, with a simple `/healthz` check. For ChatGPT cloud access, expose the local server through an HTTPS tunnel and configure the connector URL to the tunneled `/mcp` endpoint. Use `--token` whenever the server is reachable outside localhost.

If the MCP host supports only OAuth or no authentication, use `--allow-tunnel` instead of `--token`:

```sh
tpaac mcp-http --addr 127.0.0.1:8787 --root /path/to/narrow/workspace --templates-dir /path/to/tpaac/templates --allow-tunnel
```

This disables localhost Host-header protection without adding authentication. Use a temporary tunnel and a narrow `--root`.

The MCP server exposes project-oriented tools for listing templates, initializing or opening projects, validating, building, summarizing, and reading or replacing Jsonnet/Lua source files. It never exposes arbitrary shell execution. Every project path and output path must resolve inside an explicit `--root`, but agents should normally use the returned `projectId` and project-relative paths instead of managing absolute paths. Templates are read from the external `--templates-dir`; `basic` is the stable starter template, while other directories such as `companion` can be used if present but are not promised as stable built-ins.

For simple OSC or MIDI output, agents should prefer TouchOSC messages declared in `project.jsonnet` with `t.oscMsg`, `t.midiMsg`, `t.oscMessages`, `t.midiMessages`, and `t.nodeMessages`. Lua scripts are for custom state, transformations, dynamic behavior, or TouchOSC callbacks. Use `t.sharedScript(name, "lua/shared/name.lua")` plus `t.project(..., sharedScripts=[...])` when several scripts need common TouchOSC Lua code.

Generated `.tosc` files, including explicit build `--out` paths, should be treated as generated output.

The HTTP transport can use a static bearer token. With `--token` or `--allow-tunnel`, TPAAC disables the SDK localhost Host-header protection that otherwise rejects forwarded external Host headers. In HTTP mode, successful builds can return a `/downloads/...` URL for the generated `.tosc`; use `--public-url` when serving through a tunnel. Full OAuth connector metadata can be added later if a ChatGPT workspace requires it.

## Why Jsonnet?

TouchOSC project files are XML, which becomes very repetitive for generated control surfaces. Jsonnet keeps projects declarative while still supporting functions, loops, imports, and reusable component helpers. TPAAC uses the pure-Go Jsonnet runtime so the CLI can ship as a single portable binary.

## Contributing

Contributions are welcome. See [CONTRIBUTING.md](./CONTRIBUTING.md) for the
development workflow and pull request checklist. Please report suspected
vulnerabilities according to [SECURITY.md](./SECURITY.md).

## Support the project

TPAAC is free and open-source software maintained with community support. If it
saves you time, you can support ongoing maintenance through
[GitHub Sponsors](https://github.com/sponsors/sasha-ilatovskii). Sponsorship is
voluntary and does not unlock private features or roadmap priority. See
[the funding policy](./docs/FUNDING.md) for details.

## License

Licensed under the [Apache License 2.0](./LICENSE).
