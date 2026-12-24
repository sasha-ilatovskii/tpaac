# Editor Support

The editor story is intentionally lightweight while the Jsonnet v2 surface settles.

## Current Scope

- Use normal Jsonnet syntax support for `project.jsonnet`.
- Run `tpaac validate project.jsonnet` for compiler and bundling feedback.
- Run `tpaac build project.jsonnet` to produce `.tosc`.

## LSP Plan

The real LSP should be domain-specific rather than a complete Jsonnet implementation.

Good first LSP features:

- Run `tpaac validate` and surface diagnostics inline.
- Resolve `import '...'`, `t.luaScript(...)`, `t.sharedScript(...)`, and Lua `---@import` paths.
- Complete project-local Lua files inside `t.luaScript("...")` and `lua/shared/*.lua` inside `t.sharedScript("name", "...")`.
- Complete helper names and option keys from the embedded TPAAC library.
- Hover docs generated from the helper library.
- Code actions for missing files and common boilerplate.

Later features:

- Document symbols for generated node variables.
- Rename support for local node names.
- Go to definition for project-local helpers.
- Frame/geometry validation.
- Duplicate control-name warnings.
