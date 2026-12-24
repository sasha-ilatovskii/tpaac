# Contributing to TPAAC

Thanks for helping improve TPAAC. Bug reports, documentation fixes, templates,
tests, and focused code contributions are all welcome.

## Before opening a change

- Search existing issues and pull requests first.
- Open an issue before starting a large feature or a compatibility change.
- Keep TPAAC generic. Product-specific OSC mappings belong in external projects
  or optional templates, not in the compiler core.
- Do not commit generated `.tosc` files unless a test fixture explicitly needs
  one.

## Development setup

TPAAC uses the Go version declared in `go.mod`.

```sh
go test ./...
go vet ./...
```

Validate every bundled template after changing the compiler, helper library, or
layout engine:

```sh
for project in templates/*/project.jsonnet; do
  go run ./cmd/tpaac validate "$project"
done
```

Build at least the affected templates before opening a pull request:

```sh
go run ./cmd/tpaac build ./templates/basic/project.jsonnet --out /tmp/tpaac-basic.tosc
```

## Pull requests

- Add tests for new behavior and regressions.
- Update documentation and `CHANGELOG.md` when user-visible behavior changes.
- Keep commits and pull requests focused enough to review.
- Explain compatibility implications for generated `.tosc` documents.
- Confirm that tests, vet, template validation, and the relevant builds pass.

Unless explicitly stated otherwise, contributions submitted to this repository
are licensed under the Apache License 2.0.
