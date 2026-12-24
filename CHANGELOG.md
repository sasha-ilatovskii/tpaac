# Changelog

All notable changes to TPAAC are documented in this file. Entries under
**Unreleased** describe work present on the main development line.

## Unreleased

## v0.1.0 - 2026-12-24

### Added

- Prebuilt release binaries for macOS (`arm64`, `amd64`), Windows (`amd64`,
  `arm64`), and Linux (`amd64`, `arm64`) with a combined SHA-256 `checksums.txt`.

- Apache License 2.0, contribution and security guidance, a transparent funding
  policy, and GitHub Sponsors configuration.
- Continuous verification for pull requests and pushes, including tests, vet,
  race detection, formatting checks, and validation/builds of every bundled
  template.
- Build-time layout helpers backed by `SCKelemen/layout`, a layout reference
  showcase, and the interactive NOVA MIXER demo.
- Reference showcases for TouchOSC properties, messages, scripts, shared
  scripts, controls, pager tabs and layout behaviour.
- A shared compiler preflight for `validate` and `build`. It validates the
  generated TouchOSC document before serialization, with tree-path diagnostics
  for structural errors, invalid geometry/property encodings, duplicate
  sibling names/IDs, malformed messages, and invalid local-message targets.

### Changed

- The canonical Go module path now matches the public GitHub repository.
- Release archives now include the project license and notice.
- The project roadmap now prioritizes validation and safety before expanding
  the control catalog.
- `tpaac validate` is now a build-equivalent preflight, excluding only the
  final output write.

### Security

- No security fix is claimed in this release. Hardening MCP symlink and import
  file boundaries is tracked on the [roadmap](./docs/ROADMAP.md).
