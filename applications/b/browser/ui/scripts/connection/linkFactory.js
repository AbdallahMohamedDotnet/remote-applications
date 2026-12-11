import { Link, socketUrl } from "./link.js";

/**
 * Opens viewer links for one project. The socket is Remote's own relay
 * (`/api/projects/<project>/applications/<install>/socket`), which applies
 * Remote's session and membership checks; the ticket, minted by this
 * application's backend, is what the service itself verifies.
 */
export class LinkFactory {
  #backend;
  #target;
  #deviceId;
  #onViewerId;

  /**
   * @param {object} backend `remote.backend`
   * @param {string} projectId
   * @param {string} deviceId The browser's device ID; the backend derives the viewer ID from it.
   * @param {(viewerId: string) => void} [onViewerId] Told the viewer ID each time a ticket is minted.
   */
  constructor(backend, projectId, deviceId, onViewerId = () => {}) {
    this.#backend = backend;
    this.#target = { projectId };
    this.#deviceId = deviceId;
    this.#onViewerId = onViewerId;
  }

  /** Mints a one-use ticket for the service. */
  async ticket() {
    const { ticket, viewerId, context } = await this.#backend.call("ticket", {
      ...this.#target,
      query: { device: this.#deviceId },
    });
    this.#onViewerId(viewerId ?? context); // Older backends return `context`.
    return ticket;
  }

  /** The install's socket URL, without a ticket. */
  socketUrl() {
    return socketUrl(this.#backend.url("ticket", this.#target), window.location.origin);
  }

  /** Opens a link that reports to handlers (see Link). */
  open(handlers) {
    return new Link({ ticket: () => this.ticket(), url: this.socketUrl() }, handlers);
  }
}
