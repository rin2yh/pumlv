# Security Policy

## Supported Versions

Only the latest release receives security fixes. Please upgrade to the latest version from the [releases page](https://github.com/rin2yh/pumlv/releases) before reporting.

## Reporting a Vulnerability

Please **do not** open a public issue for security vulnerabilities.

Report them privately through [GitHub Private Vulnerability Reporting](https://github.com/rin2yh/pumlv/security/advisories/new). Include:

- The affected version (`pumlv --version`) and OS
- Steps to reproduce, or a proof of concept
- The impact you expect

You will get an initial response within 7 days. Once a fix is released, the advisory will be published with credit to the reporter unless you prefer otherwise.

## Scope

pumlv is a local preview server. It is intended to listen on localhost and serve only the files passed on the command line. Reports that are especially relevant:

- Reading files outside the watched paths (e.g. directory traversal via `/api/file`)
- Access to the server from other origins or hosts
- Script execution through crafted PlantUML sources
