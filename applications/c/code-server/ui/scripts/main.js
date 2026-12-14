import { registerEditor } from "./editor/controller.js";
import { openSettingsForm } from "./settings/controller.js";

export default function activate(remote) {
  registerEditor(remote);
  remote.ui.addButton(remote.slots.applicationCardActions, {
    label: "Settings",
    title: "Edit Code Server settings",
    when: (context) =>
      context.instance?.applicationId === remote.application.id &&
      context.instance?.status === "running",
    onClick: (context) => openSettingsForm(remote, context.instance.id),
  });
}
