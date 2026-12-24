# Security Policy

## Supported versions

Security fixes are applied to the latest release and the `main` branch. TPAAC is
currently pre-1.0, so users should upgrade to the newest release when a security
fix is published.

## Reporting a vulnerability

Please do not open a public issue for a suspected vulnerability. Use GitHub's
private vulnerability reporting feature on the repository's **Security** tab.
Include the affected version, reproduction steps, impact, and any suggested
mitigation.

If private vulnerability reporting is unavailable, open a minimal issue asking
the maintainers for a private contact channel without disclosing technical
details.

Relevant areas include Jsonnet evaluation, Lua import bundling, MCP filesystem
boundaries, HTTP authentication, generated-file downloads, and archive or path
handling.
