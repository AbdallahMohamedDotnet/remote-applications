# Development

Start with [local setup](setup/README.md) and the README of the application
you are changing. Read the relevant guides before editing. The [Remote
documentation](https://github.com/futrx-com/remote.futrx/tree/main/docs/dev/installable-applications)
defines the platform contract. These guides define conventions for this marketplace.

| Area | Read before changing |
| --- | --- |
| [Application](guardrails/application/README.md) | Package layout, manifest, README and capabilities |
| [Backend](guardrails/backend/README.md) | Host and container builds, private Go packages and imports |
| [Frontend](guardrails/frontend/README.md) | Extension modules, activation, disposal and styling |
| [Infrastructure](guardrails/infrastructure/README.md) | Install, upgrade and removal scripts |

## Work on one application

Use [Git sparse checkout](setup/README.md#work-on-one-application) to fetch
just your app and its development tools. Include the app id in local checks
and when pruning. CI checks the full catalog.

## Where tests live

Keep all tests in the application's [tests/ directory](guardrails/application/README.md#tests).
Mirror Go packages under `tests/backend/` and UI modules under `tests/ui/scripts/`.
Use `tests/ui/` for browser tests and `tests/` for catalog and installer tests.

## Before handoff

From the repository root, replace browser with your application id.

```sh
tools/marketplace architecture browser
tools/marketplace check browser
```

The first command uses Go, Node and npm, plus tar and gzip for apps with an installer
archive. It checks for test suites without executing application code. The
second validates the package with Remote, runs the tests and enforces
[coverage](guardrails/coverage.md) separately for host, container and UI.
Each needs at least 50% overall and 80% on changed code.
Omit the id in a full checkout to check the entire catalog. Use the
[QA guide](qa/README.md) for runtime changes. Report the checks you ran
and anything left unverified.

## Develop on your own server

Follow the [QA guide](qa/README.md) to configure your server. Run
`tools/qa-push browser` to check and deploy local edits. Use
`tools/qa-push --status browser` to inspect the package and
`tools/qa-push --restore browser` to restore the previous state of the package.
The first push and restore restart Remote for all users on the test server.

## Existing violations

```sh
tools/marketplace architecture browser --all
tools/marketplace architecture browser --prune
```

Every finding blocks validation, including any matching the legacy
[baseline](guardrails/architecture-baseline.json). Keep that file empty.
Use --all to identify matches when working on older branches. After fixing
one, use --prune to remove its obsolete entry. Omit the id for deleted
applications. CI also rejects additions to the baseline.

## Pull requests

Validation runs `tools/marketplace check-pr "origin/main"` on committed changes.
It scans the full catalog for architectural violations, even on tooling changes,
then applies the one-application and published-version checks and tests the
changed package. Release builds run the same package and architecture checks.

After the reporting workflow lands on main, it uses the validation result
and JSON report to comment on changed lines and summarize findings outside
the diff. It resolves fixed threads and reopens unresolved ones on the next
push. It reads the report as data and runs only default-branch reporting code.

- **architecture violation** means the report contains findings.
- **rejected** means validation failed.
- **ready to merge** means validation passed with a clean report. Review
  approval and merge conflicts are separate.

## Maintaining the checks

Each named rule in a guide supplies the quoted guidance for its PR comment.
Keep its identifier stable and its bullet on one line. The regression suite
requires a failing example for every rule in all four guides. Update the
check and its example together. The QA test uses a temporary package store
and stubbed SSH. Run these commands from the repository root.

```sh
tools/marketplace architecture
go -C .development/guardrails/backend/architecture test ./...
go -C .development/guardrails/backend/architecture vet ./...
node --test .development/guardrails/*.test.mjs .github/scripts/*.test.cjs
bash .development/qa/qa-push-test.sh
git diff --check
```
