# Roadmap

## Delivered foundation

- Go CLI commands for `build`, `validate`, and `version`.
- Embedded Jsonnet helper library for common TouchOSC nodes.
- Lua import bundler with `---@import` support.
- Basic template with XY, faders, and buttons.
- Binary release pipeline for macOS, Linux, and Windows.
- MCP server wrapping the Go CLI/core.
- Build-time layout helpers and reference layout projects.
- Apache-2.0 licensing, contribution/security guidance, and voluntary GitHub
  Sponsors funding.
- CI on pushes and pull requests with formatting, test, vet, race, and
  all-template validation/build gates.
- Honest compiler validation:
  `validate` and `build` share one preflight path and report document-tree
  diagnostics before any output write.

## Next: reliability release

The immediate goal is to make TPAAC trustworthy as a compiler and MCP tool,
rather than expanding the control catalog.

1. **P1 — harden MCP file boundaries**
   - Resolve and authorize the real path for every Jsonnet and Lua source read,
     including a path reached through a symlink.
   - Define limits and cancellation behaviour for untrusted Jsonnet evaluation.

2. **P1 — layout v2 and visual confidence**
   - Evolve from frame helpers into a declarative layout tree with fixed,
     grow, min/max and overlay semantics.
   - Keep text fitting explicitly approximate until it is verified against
     TouchOSC rendering.
   - Add a visual review workflow for showcase projects.

3. **P2 — reproducible delivery**
   - Write generated files atomically.
   - Add semantic negative tests and XML golden/snapshot coverage.

## Later

- Jsonnet-focused editor support.
- Language server with completions, hover docs, diagnostics, path navigation, and code actions.
- Live preview metadata.
- Component package format.
