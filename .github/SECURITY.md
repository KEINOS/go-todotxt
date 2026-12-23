# Security Policy

## Reporting a vulnerability

Report suspected vulnerabilities privately through [GitHub's vulnerability reporting form](https://github.com/KEINOS/go-todotxt/security/advisories/new). Keep vulnerability details out of public issues.

Include the affected release or commit, reproduction steps, and the expected security impact if known. A minimal example helps us investigate. You can report in English, Japanese, or Spanish.

Published advisories are available on the [Security Advisories page](https://github.com/KEINOS/go-todotxt/security/advisories).

## Reporting other bugs

Use [GitHub Issues](https://github.com/KEINOS/go-todotxt/issues) for ordinary bugs. Include a minimal reproducible example when possible.

## Go compatibility

The `go` directive in [go.mod](../go.mod) declares the minimum Go version for this branch. Include the exact library version in a vulnerability report so we can identify the affected releases.

## Security checks and CI status

| Check | Status |
| --- | --- |
| Race-enabled unit tests on the minimum and latest stable Go versions, followed by `govulncheck -test ./...` | [![UnitTests](https://github.com/KEINOS/go-todotxt/actions/workflows/unit-tests.yml/badge.svg)](https://github.com/KEINOS/go-todotxt/actions/workflows/unit-tests.yml) |
| Race-enabled unit tests on Ubuntu, macOS, and Windows | [![PlatformTests](https://github.com/KEINOS/go-todotxt/actions/workflows/platform-tests.yml/badge.svg)](https://github.com/KEINOS/go-todotxt/actions/workflows/platform-tests.yml) |
| Static analysis and lint checks | [![golangci-lint](https://github.com/KEINOS/go-todotxt/actions/workflows/golangci-lint.yml/badge.svg)](https://github.com/KEINOS/go-todotxt/actions/workflows/golangci-lint.yml) |
| CodeQL analysis | [![CodeQL-Analysis](https://github.com/KEINOS/go-todotxt/actions/workflows/codeQL-analysis.yml/badge.svg)](https://github.com/KEINOS/go-todotxt/actions/workflows/codeQL-analysis.yml) |

[Dependabot alerts](https://github.com/KEINOS/go-todotxt/security/dependabot) are available to users with repository access to those alerts. The [weekly dependency workflow](../.github/workflows/weekly-update.yml) tests proposed dependency updates and opens a pull request when the tests pass and the module files change.
