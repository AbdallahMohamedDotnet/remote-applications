# UI architecture

The host loads one entry per application. Keep registration in
`ui/scripts/main.js` and give each feature ownership of its interactions.
For a small feature, start with one named module. When several modules change
together, keep them in a feature folder. Create files only for work the feature
does.

```text
ui/
  scripts/
    main.js
    editor/
      controller.js
      urls.js
      urls.test.mjs
      window.js
    settings/
      api.js
      controller.js
      validation.js
      validation.test.mjs
      view.js
  style/
    settings.css
  tests/
    browser.test.mjs
```

| Owner | Responsibility |
| --- | --- |
| Entry | Import features, connect dependencies, register slots and delegate callbacks. Export one named `activate` function, preferably as the default. Keep other top-level declarations to literal constants. |
| Controller | Own one interaction, subscribe and dispose, order requests and update the view. |
| API | Bind calls to the current project or installation. Own paths, headers, serialization and response handling. |
| View | Render within the supplied host, accept values and report user intent through callbacks. |
| State and validation | Transform plain values. For a small popup a phase local to the controller can own the state. Extract a state module when transitions need independent tests. |

For example, the [settings controller](../../../applications/c/code-server/ui/scripts/settings/controller.js)
binds the installed instance once per popup. The view passes the edited string
to the controller, which validates it and calls the settings API. The API
owns the POST body. The view never needs an instance of the backend client.

## Dependency checks

- The checker recognizes `api.js`, `view.js`, `state.js`, `validation.js` and
  `controller.js`, including .mjs modules. Existing single-feature apps can
  also use descriptive names such as `historyApi.js`, `historyView.js`,
  `fileBrowserState.js` and `historyDrawerController.js`, or corresponding
  directories `api/`, `presentation/`, `state/` and `controllers/`.
- Keep direct fetch, socket and Remote backend operations in API modules.
  Views cannot import APIs or controllers. State and validation cannot depend
  on any of those or the DOM. Inject plain data and callbacks.
- Only use relative imports resolving to packaged JS modules and JSON.
  Literal dynamic imports and re-exports participate in the same dependency
  graph. Computed imports, cycles and production imports of tests fail.
- Put optional HTML templates in `ui/views/`, images in `ui/assets/` and
  read-only application configuration in `ui/config.json`. Treat user and
  backend data as text. Use `textContent` when rendering it.
- Keep unmodified third-party distributions in `ui/vendor/`. Include a
  nonempty LICENSE, LICENSE.txt or LICENSE.md in the distribution directory
  or a parent within vendor. Record the upstream version and update procedure
  in the application README. Review provenance and licensing separately.
