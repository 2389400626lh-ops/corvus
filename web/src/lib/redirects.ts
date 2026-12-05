// Redirect target formatting lives outside the React page so the Node tests can import it.
import type { RedirectionHost } from "../api";

/** The redirect as nginx answers it, e.g. "301 → https://example.com/…". */
export function redirectTarget(h: Pick<RedirectionHost, "forward_scheme" | "forward_domain" | "preserve_path">) {
  const scheme = h.forward_scheme === "auto" ? "$scheme" : h.forward_scheme;
  return `${scheme}://${h.forward_domain}${h.preserve_path ? "/…" : ""}`;
}
