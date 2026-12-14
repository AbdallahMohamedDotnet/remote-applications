# Application permissions

> **Status: implemented in Remote.** It is usable once the Remote release that
> includes it is published. Until then a package that declares `permissions`
> fails `tools/marketplace check` and fails to install, because older Remote
> loaders reject unknown manifest fields. Platform contract:
> [26 — Application permissions](https://github.com/futrx-com/remote.futrx/blob/qa/docs/dev/installable-applications/26-application-permissions.md).
> Design, decisions and follow-ups:
> [futrx-com/remote.futrx#531](https://github.com/futrx-com/remote.futrx/issues/531).

This guide is the marketplace side of that contract. It covers:
- what an author declares;
- what reviewers check;
- what the tooling must change before the first package can use the field.

## How it works

1. **Declare.** The author lists permissions in `application.json`.
2. **Register.** Remote reads them when the package enters its catalog, at
   boot and on every marketplace add, update or removal. It registers each
   one in its RBAC registry as `app.<id>.<action>`.
3. **Administer.** Administrators allow or deny those keys in Settings →
   Permissions, like Remote's own keys.
4. **Enforce.** Remote checks the reserved actions `use` and `host-use`
   itself: without the grant, a web route or backend call is refused (`403`),
   and the UI extension and agent tools are left out. For every other action,
   the backend reads the granted actions from `req.Caller` and decides.

The package never writes keys, roles or policy. Removing or renaming an action
in an update removes its key. Rules that administrators wrote for it are kept
but inert until the key returns. Settings → Permissions shows them as
"Application not installed" and an administrator can remove them. Only
administrators can add or change `app.*` rules in a role.

## Declare permissions

Example for Terminal. This is illustrative only: Terminal keeps its
`workspace.terminal.use` gate until Remote decides on a policy migration.

```json
{
  "id": "terminal",
  "version": "1.1.0",
  "scopes": ["project", "global"],
  "permissions": [
    {
      "action": "use",
      "description": "Open a terminal in the project container",
      "scope": "project",
      "baseline": "project-member"
    },
    {
      "action": "host-use",
      "description": "Open a terminal on the host",
      "scope": "platform",
      "baseline": "admin"
    }
  ]
}
```

Remote registers these keys:

| Key | Scope | When no rule matches |
|---|---|---|
| `app.terminal.use` | project | project members are allowed |
| `app.terminal.host-use` | platform | only administrators are allowed |

### Field rules

Remote enforces these rules when it loads the manifest. `check` fails on any
violation, and the error names the field, for example `permissions[1].scope`.

| Field | Rule |
|---|---|
| `action` | One segment matching `^[a-z][a-z0-9]*(-[a-z0-9]+)*$`, unique in the manifest. `use` (project scope only) and `host-use` (platform scope only) are reserved: Remote enforces them on the web route, UI extension, backend calls and agent tools. |
| `description` | 1–200 characters, read by administrators. State what the holder can do. |
| `scope` | `project` requires `"project"` in `scopes`. `platform` requires `"global"`. |
| `baseline` | `none` (default), `admin`, `authenticated`, or `project-member` (project scope only). |
| count | At most 16. |
| id | The application id must also be a valid key segment: it starts with a letter, has no `--`, and has no trailing hyphen. |

### Check actions in the backend

```go
if !req.Caller.Can("share") {
	return applications.Response{Status: 403}, nil
}
```

`req.Caller.Permissions` (`caller.permissions` on the wire) is a list of bare
action names such as `"share"`. It contains only this application's granted
actions, evaluated for the signed-in user at the installation's scope: project
actions for a project installation, platform actions for a global one.
Administrators hold all of them. Remote sets it on every request, browser or
agent. Members get an action through its baseline or an administrator's rule,
because the built-in member role never contains application keys. Do not read
roles or emails to rebuild authorization that a declared action can express.

## Review checklist

Reviewers already assess permissions under [CONTRIBUTING.md](../CONTRIBUTING.md).
When a package declares or changes `permissions`, also confirm:

- Each action guards a real code path. The backend calls `Caller.Can`, or the
  action is a reserved one.
- The baseline is the narrowest one that keeps the app usable. A baseline of
  `authenticated` or `project-member` grants access by default and needs a
  reason in the PR.
- Descriptions say what the holder can do, not how it is implemented.
- The README has a **Permissions** section listing each key, its default and
  its effect.
- An update that removes or renames an action describes the effect on
  existing rules in its upgrade notes. The rules become inert.
- An update that adds an action or widens a baseline says so in the PR title
  or summary.

## Tooling changes before adoption

Make these as separate tooling PRs, apart from any application release:

1. **`tools/marketplace package`:** copy `permissions` into the index entry:
   `{id, name, description, category, version, file, sha256, permissions}`.
   The signed index then carries them, so Remote can show them for consent
   before download. Remote does not read them from the index yet
   ([futrx-com/remote.futrx#531](https://github.com/futrx-com/remote.futrx/issues/531)). Today administrators see the list after the package is fetched.
2. **CI policy:** `check-pr` labels any PR whose `permissions` differ from the
   previous published version, so reviewers see the change.
3. **Adoption gate:** packages may use `permissions` only once the supporting
   Remote release is published. Until then `validate-catalog` against core
   `main` rejects the field, and that is the intended gate.
