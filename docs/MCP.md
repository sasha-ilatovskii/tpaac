# TPAAC MCP Server

TPAAC can run as a local stdio Model Context Protocol server:

```sh
tpaac mcp --root /path/to/workspace --templates-dir /path/to/tpaac/templates
```

It can also run as a Streamable HTTP MCP server:

```sh
tpaac mcp-http --addr 127.0.0.1:8787 --root /path/to/workspace --templates-dir /path/to/tpaac/templates --token "$TPAAC_MCP_TOKEN"
```

The stdio server is useful for local desktop clients such as Claude Desktop. The HTTP server exposes MCP at `http://127.0.0.1:8787/mcp` and a health check at `http://127.0.0.1:8787/healthz`.

The server exposes narrow project-oriented tools. It does not expose arbitrary shell execution.

## Filesystem Model

`--root <dir>` is required and may be repeated. Every project path, output path, read, and write must resolve inside one of these roots.

`--templates-dir <dir>` is optional. Template tools require it. Templates are external directories; v1 examples use `basic`. `companion` may be available if it exists under the configured templates directory, but it is not promised as a stable built-in template.

Generated `.tosc` files and explicit build `out` paths should be treated as generated output.

Normal agent workflow should not start by listing roots. Use project handles:

```txt
tpaac_init_project or tpaac_open_project -> projectId
tpaac_read_project_summary({ "projectId": "..." })
tpaac_read_project_file / tpaac_write_project_file with projectId
tpaac_validate_project({ "projectId": "..." })
tpaac_build_project({ "projectId": "..." })
```

## HTTP Security

Use `--token` whenever `mcp-http` is reachable beyond localhost. The HTTP transport requires `Authorization: Bearer <token>` on `/mcp` when a token is configured. `/healthz` never requires a token.

For ChatGPT custom connector testing, expose the local HTTP server through an HTTPS tunnel and configure the connector URL to the tunneled `/mcp` endpoint. Prefer a narrow `--root`, not your whole home directory.

When `--token` is set, `mcp-http` disables the SDK localhost Host-header protection so HTTPS tunnels can forward external Host headers to the local listener. Without `--token`, that protection remains enabled and tunneled requests to a localhost listener may return `403 Forbidden`.

If your MCP host supports only OAuth or no authentication, use:

```sh
tpaac mcp-http --addr 127.0.0.1:8787 --root /path/to/narrow/workspace --templates-dir /path/to/tpaac/templates --allow-tunnel
```

`--allow-tunnel` disables localhost Host-header protection without adding authentication. Use it only with a temporary tunnel and a narrow `--root`.

This is static-token HTTP MCP, not a full OAuth connector implementation. If a ChatGPT workspace requires OAuth protected-resource metadata, add OAuth support as a follow-up.

## Tools

### `tpaac_list_templates`

List immediate template directories in `--templates-dir`.

Input:

```json
{}
```

Output:

```json
{ "templates": ["basic"] }
```

### `tpaac_list_roots`

List filesystem roots where TPAAC MCP tools may operate.

Input:

```json
{}
```

Output:

```json
{ "roots": ["/path/to/workspace"] }
```

### `tpaac_open_project`

Open an existing project and return a handle.

Input:

```json
{ "path": "./my-controller" }
```

Output:

```json
{
  "projectId": "my-controller-a1b2c3d4",
  "projectPath": "my-controller",
  "projectFile": "project.jsonnet"
}
```

### `tpaac_init_project`

Create a project from a template. The target directory must be missing or empty.

Input:

```json
{
  "name": "my-controller",
  "template": "basic"
}
```

Output:

```json
{
  "projectId": "my-controller-a1b2c3d4",
  "projectPath": "my-controller",
  "projectFile": "project.jsonnet",
  "files": ["project.jsonnet"]
}
```

### `tpaac_validate_project`

Run the TPAAC validation pipeline.

Input:

```json
{ "projectId": "my-controller-a1b2c3d4" }
```

Output:

```json
{
  "ok": true,
  "bundleMessage": "No referenced Lua scripts found",
  "diagnostics": []
}
```

### `tpaac_build_project`

Build the `.tosc` file.

Input:

```json
{
  "projectId": "my-controller-a1b2c3d4",
  "out": "dist/controller.tosc"
}
```

Output:

```json
{
  "ok": true,
  "bundleMessage": "No referenced Lua scripts found",
  "tosc": "dist/controller.tosc",
  "downloadUrl": "https://example.ngrok-free.app/downloads/abc123/controller.tosc",
  "diagnostics": []
}
```

`downloadUrl` is only returned by `mcp-http` when the server knows its public URL. Use `--public-url <url>` for tunnels if automatic host detection is not enough.

### `tpaac_read_project_summary`

Return a high-level project summary.

Input:

```json
{ "projectId": "my-controller-a1b2c3d4" }
```

Output:

```json
{
  "projectId": "my-controller-a1b2c3d4",
  "projectPath": "my-controller",
  "projectFile": "project.jsonnet",
  "jsonnetFiles": ["project.jsonnet"],
  "luaScripts": [],
  "sharedScripts": [],
  "luaImports": [],
  "generated": { "tosc": ["project.tosc"] }
}
```

### `tpaac_read_project_file`

Read a project-relative `.jsonnet`, `.libsonnet`, or `.lua` file.

Input:

```json
{
  "projectId": "my-controller-a1b2c3d4",
  "path": "project.jsonnet"
}
```

### `tpaac_write_project_file`

Create or replace a project-relative `.jsonnet`, `.libsonnet`, or `.lua` file.

Input:

```json
{
  "projectId": "my-controller-a1b2c3d4",
  "path": "project.jsonnet",
  "content": "local t = import 'tpaac.libsonnet';\n"
}
```

Old absolute path inputs remain supported for compatibility, but new agents should use `projectId` and project-relative file paths.

## TouchOSC Messages

TPAAC projects compile to TouchOSC layouts. A layout is primarily a node tree plus messages.

For simple OSC or MIDI output, prefer TouchOSC messages in `project.jsonnet` before writing Lua scripts. Use `t.oscMsg`/`t.oscMessages` for OSC, `t.midiMsg`/`t.midiMessages` for MIDI, and `t.nodeMessages` when a control needs several message types. Agents should inspect `tpaac_list_message_helpers` before creating Lua for OSC/MIDI routing. Lua is appropriate for custom state, transformations, dynamic behavior, TouchOSC callbacks, or logic that messages cannot express.

## TouchOSC Shared Scripts

For advanced Lua shared by several control/root scripts, use a named Shared Script (TouchOSC 1.5.1 build 255+):

```jsonnet
local common = t.sharedScript('common', 'lua/shared/common.lua');

t.project(root, sharedScripts=[common])
```

Load it from a control or root source file with TouchOSC's native `require('common')`. This is not Lua's normal module loader. Shared Script source cannot itself call `require`; `---@import "lib/name"` is still available as a TPAAC build-time import. `tpaac_read_project_summary` returns the name/path pairs under `sharedScripts`.

Example message attachment:

```jsonnet
local t = import 'tpaac.libsonnet';

local button = t.buttonNode('note-c4', t.frame(40, 40, 80, 80), {
  interactive: t.on(),
  grabFocus: t.on(),
  buttonType: t.btnMomentary(),
}) + t.oscMessages([
  t.oscMsg({
    send: '1',
    path: t.simplePath('/midi/note'),
    arguments: t.multiArgs([
      t.constInt('60'),
      t.valInt('x'),
    ]),
    triggers: t.anyTrigger('x'),
  }),
]);
```

### Schema Helpers

`tpaac_list_node_helpers` returns available Jsonnet helper signatures, including `sharedScript(name, src)`. Controls/nodes are the primary TouchOSC structure.

`tpaac_list_message_helpers` returns available TouchOSC OSC, MIDI, and local message helper signatures. Messages are the preferred mechanism for simple OSC/MIDI output.

`tpaac_list_option_keys` returns known option keys, optionally filtered by `controlType`.

## Resources

```txt
tpaac://docs/agent-guide
tpaac://docs/editor
tpaac://docs/mcp
tpaac://schema/node-helpers
tpaac://schema/message-helpers
tpaac://schema/option-keys
```

## Prompts

`create_tpaac_project` guides an agent through initializing from a template, editing Jsonnet, using messages before Lua for direct output, validating, and building.

`edit_tpaac_project` guides an agent through inspecting, editing, using messages before Lua for direct output, validating, and building an existing project.
