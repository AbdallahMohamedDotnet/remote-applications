# Remote Applications

Reviewed applications for [remote.futrx](https://github.com/futrx-com/remote.futrx).

## Submit an application

1. Fork this repository.
2. Add your application to `applications/<first letter>/<id>/`, for example
   `applications/h/hello-remote/`. The format is documented in
   [installable applications](https://github.com/futrx-com/remote.futrx/tree/main/docs/dev/installable-applications).
3. Open a pull request. Change one application per pull request.

Every application here is licensed under [AGPL-3.0-or-later](LICENSE), the
license of Remote. Submitting one means you license it the same way.

## Update an application

Change its files and bump `version` in `application.json`. A published version
cannot be changed.

## Check locally (optional)

Pull requests are checked automatically. To run the same checks first (needs Go
and Node.js):

```sh
git clone https://github.com/futrx-com/remote.futrx .core
tools/marketplace check <id>
```

## Try it on a QA server (optional)

With SSH access to a Remote QA server, you can run your working-tree copy of an
application there before it is released, with no commit or push:

```sh
cp .core/.qa.env.example .qa.env   # fill in your QA server
tools/qa-push <id>                 # check it, then put your copy on QA
tools/qa-push --status             # which applications on QA are pushed copies
tools/qa-push --restore <id>       # put the Marketplace release back
```

Only the application changes on QA. It goes into Remote's package store, where
Marketplace releases live, so the Remote build is left alone and later Remote
deploys keep your copy.

The first push replaces the release and restarts Remote to load it. After that,
pushes update the copy in place within seconds: `ui/` is served from the new
files, the host `backend/` is rebuilt on its next call, and `infra/` files are
copied into running copies by `tools/qa-sync/<id>.sh` when the application has
one. A changed `application.json`, `skills/` or `backend/container/` still takes
a full push, which restarts Remote and re-provisions running copies. See
`tools/qa-push --help`.

## After you submit

A reviewer reads your pull request. Once it is merged, it is published as a
release of this repository that Remote administrators can install.
