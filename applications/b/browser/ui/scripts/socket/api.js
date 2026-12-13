/**
 * A socket of this project's running Browser install, through Remote's
 * socket relay: `ws` for the display, `instructions` for the rules. The
 * relay checks the viewer's session and project, and nothing else can reach
 * the service, so the connection needs no ticket.
 */
export async function socketUrl(applicationId, projectId, origin, fetchJSON = fetch, path = "ws") {
  const project = encodeURIComponent(projectId);
  const response = await fetchJSON(`/api/projects/${project}/applications`, { credentials: "same-origin" });
  if (!response.ok) throw new Error(`Could not list the project's applications (${response.status}).`);
  const installs = await response.json();
  const browser = installs.find((i) => i.applicationId === applicationId && i.scope === "project" && i.status === "running");
  if (!browser) throw new Error("Browser is not running in this project.");
  const url = new URL(`/api/projects/${project}/applications/${encodeURIComponent(browser.id)}/socket/${path}`, origin);
  url.protocol = url.protocol === "https:" ? "wss:" : "ws:";
  return url.href;
}

export class InstructionsApi {
  #url;
  #WebSocket;

  /**
   * @param {() => Promise<string>} url A fresh socket URL for the service's /instructions.
   * @param {typeof WebSocket} [WebSocketClass]
   */
  constructor(url, WebSocketClass = globalThis.WebSocket) {
    this.#url = url;
    this.#WebSocket = WebSocketClass;
  }

  /**
   * One exchange with the service: its current state, or, given a message,
   * the state after it saved the message.
   */
  async exchange(message) {
    const socket = new this.#WebSocket(await this.#url());
    return new Promise((resolve, reject) => {
      let sent = false;
      socket.onmessage = ({ data }) => {
        const state = JSON.parse(data);
        if (message && !sent && !state.error) {
          sent = true;
          socket.send(JSON.stringify(message));
          return;
        }
        socket.close();
        resolve(state);
      };
      socket.onclose = () => reject(new Error("Could not reach Browser in this project."));
    });
  }
}
