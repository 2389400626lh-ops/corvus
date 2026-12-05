// Pure IP list entry parsing and source host formatting helpers; no imports so Node tests can load it.

export function parseListItems(text: string): string[] {
  return [...new Set(text.split(/\r?\n/).map((s) => s.trim()).filter(Boolean))];
}

export function sourceHost(u: string): string {
  try { return new URL(u).host; } catch { return u; }
}
