# Infrastructure guardrails

## Scripts

- `strict-shell` Start infra shell scripts with a Bash shebang and set -euo pipefail before running commands so failures stop installation.
- `download-pipe` Avoid piping curl or wget directly into a shell. Download to a temporary file and verify its pinned checksum before running it.

The marketplace also runs bash -n. Review downloads for pinned checksums,
including downloads spread across multiple lines. The pipe check covers direct
single-line pipelines only. Keep provisioning idempotent and cleanup safe after
a partial install. Prefer manifest services, ports and health checks where
supported. Keep credentials out of arguments, output, responses and logs.
Verify install, repeated install, upgrade and removal in a disposable project.
