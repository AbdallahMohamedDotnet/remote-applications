---
name: hello-permissions
description: Explain and verify the Hello Permissions example application's declared RBAC permissions. Use when a user asks how app.hello-permissions actions are granted, enforced or tested.
---

# Hello Permissions

Hello Permissions declares four actions. Remote registers them as
`app.hello-permissions.<action>`:

- `use` (project) and `host-use` (platform) are enforced by Remote before a
  request reaches the application.
- `count-visits` and `reset-visits` (platform) are enforced by the backend with
  `Caller.Can`. A caller without the action receives a 403 and nothing changes.

When asked to verify an installation, read the installed application's
permissions in the administrator roles screen, then confirm that a member
without `reset-visits` is refused by `POST visits/reset` and an administrator
is allowed. Do not edit roles or rules yourself; report what an administrator
should grant.
