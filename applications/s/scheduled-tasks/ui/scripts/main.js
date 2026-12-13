import { installed, mountTaskTrigger } from "./taskTrigger.js";

export default function activate(remote) {
  remote.ui.register(
    remote.slots.chatHeaderActions,
    (host, context) => mountTaskTrigger(host, remote, context),
    { when: (context) => Boolean(context.chatId && installed(remote, context.projectId)) },
  );
}
