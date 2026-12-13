# Application QA

Run `tools/marketplace check <id>` first. Use a disposable project for
runtime tests. For an unreleased application, copy its package from
`applications/<letter>/<id>/` into an empty `applications/<id>/` in a
local Remote checkout. Keep this copy out of Remote commits. Follow
[Remote's setup guide](https://github.com/futrx-com/remote.futrx/tree/main/.development/setup)
to run that build locally. For an authorized QA deployment follow
[Remote's QA guide](https://github.com/futrx-com/remote.futrx/tree/main/.development/qa)
and use the local working tree.

1. Install in each supported scope. Verify declared settings, permissions and
   readiness, including the host and container programs that should start.
2. Exercise the changed behavior and at least one failure path. Check cleanup
   after reopening the UI, reconnecting and changing projects where applicable.
3. Upgrade from the previous release with existing data. Verify repeated
   provisioning and the documented data retention behavior.
4. Remove the app. Check resources and project files against the README.
   Record the build, version, results and any skipped steps without credentials.
