export function toMs(t: number | string): number {
  if (typeof t === "number") return t > 1e12 ? t : t * 1000;
  const n = Number(t);
  if (!Number.isNaN(n)) return n > 1e12 ? n : n * 1000;
  return Date.parse(t);
}

export function fmtBytes(n: number | null | undefined): string {
  if (n == null || Number.isNaN(n)) return "–";
  const u = ["B", "KB", "MB", "GB", "TB"];
  let i = 0; let v = n;
  while (Math.abs(v) >= 1024 && i < u.length - 1) { v /= 1024; i++; }
  return `${v.toFixed(i === 0 || v >= 100 ? 0 : 1)} ${u[i]}`;
}

export function fmtMs(n: number | null | undefined): string {
  if (n == null || Number.isNaN(n)) return "–";
  if (n >= 1000) return (n / 1000).toFixed(2) + " s";
  return Math.round(n) + " ms";
}

export function fmtUptime(s: number): string {
  const d = Math.floor(s / 86400), h = Math.floor((s % 86400) / 3600), m = Math.floor((s % 3600) / 60);
  if (d) return `${d}d ${h}h`;
  if (h) return `${h}h ${m}m`;
  return `${m}m ${Math.floor(s % 60)}s`;
}

export function fmtNum(n: number | null | undefined, digits = 0, locale = "en-US"): string {
  if (n == null || Number.isNaN(n)) return "–";
  return n.toLocaleString(locale, { maximumFractionDigits: digits });
}

export function fmtCompact(n: number | null | undefined, locale = "en-US"): string {
  if (n == null || Number.isNaN(n)) return "–";
  const a = Math.abs(n);
  if (a < 1e4) return fmtNum(n, a < 10 && n % 1 ? 1 : 0, locale);
  // Round first: 999,950 rounds to "1000.0" K, which belongs to the next unit (1M).
  const units: [number, string][] = [[1e3, "K"], [1e6, "M"], [1e9, "B"]];
  let i = a >= 1e9 ? 2 : a >= 1e6 ? 1 : 0;
  let shown = (n / units[i][0]).toFixed(1);
  if (i < units.length - 1 && Math.abs(Number(shown)) >= 1000) {
    i += 1;
    shown = (n / units[i][0]).toFixed(1);
  }
  return shown.replace(/\.0$/, "") + units[i][1];
}
