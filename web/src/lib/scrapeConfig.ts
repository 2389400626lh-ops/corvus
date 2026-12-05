// Pure Prometheus scrape config generator for API tokens; no imports so Node tests can load it.

export function scrapeConfig(token: string, host: string): string {
  return [
    "scrape_configs:",
    "  - job_name: corvus",
    "    scheme: https",
    "    metrics_path: /metrics",
    "    authorization:",
    "      type: Bearer",
    `      credentials: ${token}`,
    "    tls_config:",
    "      insecure_skip_verify: true  # self-signed console certificate",
    "    static_configs:",
    `      - targets: ["${host}"]`,
  ].join("\n");
}
