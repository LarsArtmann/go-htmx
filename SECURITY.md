# Security Policy

## Supported Versions

This library is before 1.0. Only the latest release receives security fixes.

## Reporting a Vulnerability

Do not open a public issue or pull request for a vulnerability. Use GitHub's private vulnerability reporting: `https://github.com/LarsArtmann/go-htmx/security/advisories/new`, with a description and steps to reproduce. Reports are acknowledged within 72 hours and coordinated under responsible disclosure, including a CVE request through GitHub's advisory system where appropriate.

Until the repository has that remote, report to the maintainer privately.

## Contact

Security contact: the GitHub advisory link above. No security.txt yet; it lands with the project website.

## Security Practices

- The redirect guard `SafeRedirectPath` is the single place a redirect target is checked. Every redirect in this library goes through it, and its test table covers backslashes, scheme-relative paths and off-site hosts.
- `SafeDetail` never echoes the text of a server fault. Client faults (4xx) describe the caller's input; 5xx get the go-error-family public default message.
- `Render` buffers a page before it writes, so a failed render cannot leak a partial document.
- The vendored JavaScript in `static/` is pinned: each bundle's sha256 is asserted in `static/static_test.go`, and Renovate watches the four version constants so an update arrives as a reviewed pull request.
- CI runs `govulncheck` over the workspace and `gitleaks` on demand. The library adds no runtime dependency beyond `go-error-family`.

## Scope

This is a library: it serves HTTP only through the handlers an application mounts. CSRF and CSP are the application's middleware (the fleet's `httputil`); this library does not provide them.

## Dependency Reports

The static module embeds third-party JavaScript: htmx, the SSE extension and idiomorph, all 0BSD. Their provenance is recorded in `docs/static-js.md`.
