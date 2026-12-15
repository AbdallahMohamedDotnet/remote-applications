# Application permissions

> **Status:** Supported by Remote from the release that includes
> [futrx-com/remote.futrx#531](https://github.com/futrx-com/remote.futrx/issues/531);
> do not publish packages that use it before that release. Until then a package
> that declares `permissions` fails `tools/marketplace check` and fails to
> install. Platform contract:
> [26 — Application permissions](https://github.com/futrx-com/remote.futrx/blob/qa/docs/dev/installable-applications/26-application-permissions.md).

This guide is the marketplace side of that contract. It covers:
- what an author declares;
- what reviewers check;
- what the tooling must change before the first package can use the field.

## How it works

The author declares permissions in `application.json`. Remote registers them
as `app.<id>.<action>`, administrators grant them, and Remote or the backend
enforces them. The package never writes keys, roles or policy. Registration,
enforcement, inert rules after a removal or rename, and the administrator
workflow are in
[26 — Application permissions](https://github.com/futrx-com/remote.futrx/blob/qa/docs/dev/installable-applications/26-application-permissions.md).

## Declare permissions

Worked example: [Hello Remote](../applications/h/hello-remote/) declares `project-use`, `count-visits` and `inspect`. Its backend checks the last two with `Caller.Can`.

Example for Terminal. This is illustrative only: Terminal keeps its
`workspace.terminal.use` gate until Remote decides on a policy migration.

```json
{
  "id": "terminal",
  "version": "1.1.0",
  "scopes": ["project", "global"],
  "permissions": [
    {
      "action": "project-use",
      "description": "Open a terminal in the project container",
      "scope": "project",
      "baseline": "project-member"
    },
    {
      "action": "platform-use",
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
| `app.terminal.project-use` | project | project members are allowed |
| `app.terminal.platform-use` | platform | only administrators are allowed |

### Field rules

Remote enforces these rules when it loads the manifest. `check` fails on any
violation, and the error names the field, for example `permissions[1].scope`.

| Field | Rule |
|---|---|
| `action` | One segment matching `^[a-z][a-z0-9]*(-[a-z0-9]+)*$`, unique in the manifest. `project-use` (project scope only) and `platform-use` (platform scope only) are reserved: Remote enforces them on the web route, UI extension, backend calls and agent tools. |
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

Do not read roles or emails to rebuild authorization that a declared action
can express. What `req.Caller.Permissions` contains, and its wire format, are in
[Application backends](https://github.com/futrx-com/remote.futrx/blob/qa/docs/dev/installable-applications/15-application-backends.md#caller-permissions).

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
