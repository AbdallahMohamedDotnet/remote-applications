import { createSettingsApi } from "./api.js";
import { validateSettingsText } from "./validation.js";
import { mountSettingsView } from "./view.js";

export function openSettingsForm(remote, instanceId) {
  const api = createSettingsApi(remote.backend, instanceId);
  return remote.ui.openPopup({
    title: "Code Server settings",
    width: 760,
    mount(body) {
      const view = mountSettingsView(body, instanceId, submit);
      let phase;
      function update(next, message, value) {
        if (phase === "closed") return;
        phase = next;
        view.render({ phase, message, value });
      }

      async function submit(value) {
        if (phase !== "ready") return;
        try {
          validateSettingsText(value);
        } catch (error) {
          update("ready", error.message);
          return;
        }
        update("saving", "Saving…");
        try {
          const reply = await api.save(value);
          update("ready", "Settings saved.", reply.settings);
        } catch (error) {
          update("ready", error.message);
        }
      }

      update("loading", "Loading settings…");
      api.load().then(
        (reply) => update("ready", "", reply.settings),
        (error) =>
          update("unavailable", "Could not load settings: " + error.message),
      );
      return () => {
        phase = "closed";
        view.dispose();
      };
    },
  });
}
