# Application guardrails

## Package

- `location` Put each application in `applications/<first letter>/<id>/` using lowercase letters, digits and dashes. Match the directory to the manifest id.
- `manifest` Provide a valid application.json object with a nonempty string version so Remote can identify the release.
- `readme` Add a nonempty README.md describing installation, use, verification, upgrades and removal.
- `layout` Keep only application.json, README.md and the capability directories backend, ui, infra, skills, tests and docs at the application root.
- `regular-files` Use regular files and directories only. Remove symlinks and special files from the package.

Remote's loader owns the full manifest schema. Review each declared capability
against the implementation. Only expose settings a user can actually configure,
declare the scopes the application supports and omit unused directories.
Document any persistent data and what survives removal. Never include credentials
or generated development artifacts. See the [platform contract](https://github.com/futrx-com/remote.futrx/tree/main/docs/dev/installable-applications).
