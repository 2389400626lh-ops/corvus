// DNS credential naming lives outside the React components so the Node tests can import it.
import type { DnsCredential } from "../api";
import type { DnsProvider } from "../hooks/useDnsProviders";

/** Next free automatic name ("Cloudflare", "Cloudflare 2", ...), as the server picks it. */
export function autoCredName(list: DnsCredential[], providers: DnsProvider[], provider: string): string {
  const base = providers.find((p) => p.id === provider)?.name ?? provider;
  const used = new Set(list.map((c) => c.name));
  let name = base;
  for (let i = 2; used.has(name); i++) name = `${base} ${i}`;
  return name;
}
