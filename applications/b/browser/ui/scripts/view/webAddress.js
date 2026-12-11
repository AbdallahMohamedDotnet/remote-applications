/** What the address field shows and what it navigates to. */
export class WebAddress {
  /** The host a URL is shown as, without `www.`. */
  static host(url) {
    try {
      return new URL(url).host.replace(/^www\./, "");
    } catch {
      return url;
    }
  }

  /**
   * The URL typed text navigates to: an address as given, something that
   * looks like a host name over HTTPS, and anything else as a search.
   */
  static resolve(text) {
    const input = text.trim();
    if (!input) return undefined;
    if (/^https?:\/\//i.test(input)) return input;
    if (/^(?:localhost|[^\s/]+\.[^\s/]+|\[[0-9a-f:]+\])(?::\d+)?(?:\/|$)/i.test(input)) return "https://" + input;
    return "https://www.google.com/search?q=" + encodeURIComponent(input);
  }
}
