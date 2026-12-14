export const SPARK_ICON =
  '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" ' +
  'stroke-linecap="round" stroke-linejoin="round"><path d="m12 3 1.3 4.2L17.5 9l-4.2 1.8L12 15l-1.3-4.2L6.5 9l4.2-1.8L12 3Z"/>' +
  '<path d="m18.5 14 .7 2.3 2.3.7-2.3.7-.7 2.3-.7-2.3-2.3-.7 2.3-.7.7-2.3Z"/></svg>';

export const SPARK_BUTTON_ICON = SPARK_ICON.replace(
  "<svg ",
  '<svg width="16" height="16" '
);

export const ACTION_SLOTS = [
  ["sidebarHeaderActions", "Sidebar header"],
  ["sidebarSearchActions", "Sidebar search"],
  ["projectRowActions", "Project row"],
  ["chatHeaderActions", "Chat header"],
  ["composerActions", "Chat composer"],
];
