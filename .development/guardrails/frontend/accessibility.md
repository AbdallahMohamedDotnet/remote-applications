# Accessibility review

- Prefer native buttons, labels, inputs and forms. Give icon-only actions an
  accessible name and hide decorative icons from assistive technology.
- Tab through every action in both directions. Keep a visible focus indicator.
  Exercise Enter and Space for buttons and Escape for dismissible surfaces.
  Check focus returns to the opener when the host closes a popup.
- Describe the state of toggles with `aria-expanded` or `aria-pressed` as
  appropriate. Expose asynchronous feedback through a status region. Explain
  errors in text and keep entered values available for correction.
- Check empty, loading, saving, unavailable, error and success states.
  Use readable contrast in both themes and allow long messages to wrap.
  At 320 CSS pixels and at increased zoom, keep controls reachable and limit
  horizontal scrolling to content that needs it, such as a code diff.
- Use role and label locators in browser tests. Manually check keyboard,
  focus order and announcements in the real host before release.
