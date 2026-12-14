# Hello Permissions

The catalog's worked example of
[application permissions](../../../.development/application-permissions.md).
The application declares four actions in `application.json`. Remote registers
them as `app.hello-permissions.<action>` in its RBAC registry, enforces the
reserved `use` and `host-use`, and the Go backend checks the other two with
`req.Caller.Can`. A visit counter and a panel make each decision visible.

> **Adoption gate.** `permissions` needs the Remote release that includes
> [futrx-com/remote.futrx#530](https://github.com/futrx-com/remote.futrx/pull/530).
> Until it is published, `tools/marketplace check` against core `main` rejects
> this package and Remote refuses to install it. Do not publish it before then.

The application has no infrastructure: no base image, install script, service,
port or container code. It installs on a host without LXD (a server-wide
installation) and in projects where LXD is available.

`globallyInstalledInsideContainers` is `false`, so a server-wide install is
one global instance, not a copy in every project. Without infrastructure that
instance needs no container. That is the installation the platform-scoped
actions below apply to.

## What it does

- `backend/` — a host Go backend (`backend/main.go` composes
  `backend/internal/greetings`) with these routes:

  | Route | Authorization |
  |---|---|
  | `GET hello` | Any caller Remote admits (`use` or `host-use`) |
  | `GET permissions` | Any admitted caller. Returns `{"permissions": [...]}` from `Caller.Permissions`, an empty list when nothing is granted |
  | `GET visits` | Any admitted caller |
  | `POST visits` | `Caller.Can("count-visits")`, otherwise 403 |
  | `POST visits/reset` | `Caller.Can("reset-visits")`, otherwise 403 |

  The check runs first, before any change or event. The counter is stored in
  the installation's data directory and survives restarts. Each counted visit
  publishes `greetings.greeted`.
- `ui/` — a panel under the applications list. It asks `GET permissions` which
  actions the caller holds, because UI extensions are not given them, lists the
  four declared actions as granted or not, shows the counter, and offers
  **Count visit** and **Reset**. A button is disabled unless its action is
  granted. A 403 from the backend is still shown as a clear message in case a
  grant changed after the panel loaded.
- `skills/hello-permissions/` — an agent skill that explains and verifies the
  permissions.

## Permissions

| Key | Scope | Default (baseline) | Effect |
|---|---|---|---|
| `app.hello-permissions.use` | project | project members | Open Hello Permissions in a project. Enforced by Remote on the UI extension and backend calls. |
| `app.hello-permissions.host-use` | platform | any signed-in user | Open the server-wide installation. Enforced by Remote. |
| `app.hello-permissions.count-visits` | platform | any signed-in user | Count a greeting visit on the server-wide installation. Enforced by the backend. |
| `app.hello-permissions.reset-visits` | platform | administrators | Reset the server-wide visit counter. Enforced by the backend. |

The `authenticated` baselines grant `host-use` and `count-visits` to every
signed-in user so the demo works without configuring roles. This is a demo
choice. An administrator can override any baseline with a rule in Remote's
permissions screen.

Scope limits what a backend sees. `Caller.Permissions` lists only the actions
that apply at the installation's scope. On a project installation it can hold
`use` only, so `count-visits` and `reset-visits` (platform actions) are refused
there. The visit counter is a feature of the server-wide installation.

Upgrade notes: this is the first version. Removing or renaming an action in a
later version leaves rules for the old key inert.

## Installing it

Install **Hello Permissions** from the marketplace as a server-wide
installation, or in a project. The optional **Greeting** input changes the
word the `hello` route uses.

## Verifying it

1. As an administrator open the applications panel of the server-wide
   installation. `host-use`, `count-visits` and `reset-visits` show as granted,
   `use` shows as not applicable here (it is a project action), and both
   buttons work. In a project the reverse holds: `use` can be granted and the
   platform actions are not applicable.
2. As a member whose role has no `reset-visits`, **Reset** is disabled. A direct
   `POST visits/reset` returns 403 and the counter is unchanged.
3. Remove `count-visits` from a member (a deny rule) and confirm **Count visit**
   disables and `POST visits` returns 403.
4. Restart Remote and confirm the counter keeps its value.

## Upgrading and removing

An upgrade keeps the counter. Removing the application deletes its data
directory with the counter, and leaves any permission rules inert.

## Developing it

From the marketplace root, against a core checkout that includes #530:

```sh
CORE=/path/to/core tools/marketplace architecture hello-permissions
CORE=/path/to/core tools/marketplace check hello-permissions
```
