---
description: "How to run n8n behind Corvus: proxy host setup on port 5678, N8N_PROXY_HOPS and N8N_WEBHOOK_URL (or WEBHOOK_URL), WebSocket timeouts, protecting the editor with a Login page while keeping webhooks open, and the CVE-2026-21858 virtual patch."
keywords: [n8n, reverse proxy, N8N_PROXY_HOPS, N8N_WEBHOOK_URL, WEBHOOK_URL, WebSocket, login page, webhooks, CVE-2026-21858]
---

# n8n behind Corvus

n8n workflows often need public webhooks or forms while the editor itself should stay
protected. Corvus lets you put a **Login page** in front of the editor and leave only
the webhook and form paths open under **Paths without sign-in**, while still applying
bans, security rules and virtual patches to every request.

## 1. Add the proxy host { #add-the-proxy-host }

Give n8n its own subdomain such as `n8n.example.com` rather than a subpath: n8n's
[deployment environment variables documentation](https://docs.n8n.io/hosting/configuration/environment-variables/deployment/)
warns that setting `N8N_PATH` behind a reverse proxy can break folder navigation.

Put n8n on a Docker network it shares with Corvus (see
[Connect Corvus to your other containers](../getting-started/first-host.md#before-you-start))
and create a proxy host:

| Field | Value |
|---|---|
| Domains | `n8n.example.com` |
| Scheme | `http` |
| Host / IP | the n8n container name, for example `n8n` |
| Port | `5678` |

In the **TLS** section, request a Let's Encrypt certificate (or pick an existing one)
and turn on **Force HTTPS**. See [Certificates](../proxy/certificates.md) if the host
has no certificate yet.

## 2. Configure n8n for a reverse proxy { #configure-n8n }

Set these environment variables on the n8n container so n8n trusts Corvus's forwarding
headers and builds public HTTPS URLs (see n8n's
[webhook URL configuration](https://docs.n8n.io/hosting/configuration/configuration-examples/webhook-url/)
and [deployment variables](https://docs.n8n.io/hosting/configuration/environment-variables/deployment/)):

```yaml
services:
  n8n:
    image: docker.n8n.io/n8nio/n8n:latest
    environment:
      - N8N_HOST=n8n.example.com
      - N8N_PROTOCOL=https
      - N8N_EDITOR_BASE_URL=https://n8n.example.com/
      - N8N_WEBHOOK_URL=https://n8n.example.com/
      # For n8n versions before 2.35.0, set WEBHOOK_URL instead (deprecated in 2.35.0):
      # - WEBHOOK_URL=https://n8n.example.com/
      - N8N_PROXY_HOPS=1
```

- **`N8N_PROXY_HOPS=1`**: tells n8n there is one reverse proxy (Corvus) in front of it.
  Without this, n8n does not trust `X-Forwarded-For` and its rate limiter logs errors
  about the header. Corvus overwrites `X-Forwarded-For` with the single verified visitor
  IP; see [What your service receives](../proxy/proxy-hosts.md#what-your-service-receives).
- **`N8N_HOST`**, **`N8N_PROTOCOL=https`** and **`N8N_EDITOR_BASE_URL`**: make the
  editor and OAuth callbacks use your public HTTPS address.
- **`N8N_WEBHOOK_URL`** (formerly **`WEBHOOK_URL`**, deprecated from n8n 2.35.0): sets
  the base URL shown in webhook nodes. Without it, n8n displays
  `http://localhost:5678/webhook/...`.

Restart n8n after changing these variables.

## 3. WebSocket support and timeouts { #websocket-and-timeouts }

The n8n editor receives live execution updates over `/rest/push` (the default
`N8N_PUSH_BACKEND` is `websocket`).

- **WebSocket support** is turned on by default for new proxy hosts.
- If you imported the host from Nginx Proxy Manager and WebSocket was off in NPM, it
  stays off after import and the n8n editor shows *"connection lost"*. Edit the host and
  turn **WebSocket support** on.
- With **WebSocket support** enabled and **Upstream timeout** left empty, Corvus raises
  the default upstream read/send timeout from 60 seconds to **1 hour**, which keeps
  `/rest/push` open and gives synchronous webhooks time to wait for a long workflow to
  finish before replying. See [Forward target](../proxy/proxy-hosts.md#forward-target).

## 4. Put the editor behind a Login page, leave webhooks open { #login-page-open-webhooks }

Putting a Corvus **Login page** in front of the host adds an extra authentication layer
before anyone can reach the n8n editor, while letting external services call webhooks
without a session (see [Login page](../security/login-page.md)).

1. Edit the n8n proxy host and open **Protection**.
2. Set **Require sign-in** to **Login page** and choose **One PIN or password** or
   **Sign-in users**.
3. Under **Paths without sign-in**, add only the paths that external callers need:
   - `/webhook/` and `/webhook-waiting/` for production webhooks and wait-node callbacks.
   - `/form/` and `/form-waiting/` if you publish n8n forms.
   - `/webhook-test/` only while testing a webhook from an external service in the editor
     (remove it again when you are done).
   - `/api/` only if you call n8n's public REST API with an API key.
4. Click **Save & deploy**.

Each entry in **Paths without sign-in** matches the start of the path as plain text, so
always end a prefix with `/`: `/webhook/` matches `/webhook/order`, whereas `/webhook`
would also match `/webhook-anything`. Percent-encoded separators and path-traversal
tricks (`%2F`, `%5C`, `%2E`, `/../`, `/..;`) are never exempted. Automatic bans,
security rules and attack-pattern blocking still apply to every exempted path. See
[Paths without sign-in](../security/login-page.md#paths-without-sign-in).

Requests to non-exempt paths without a valid session are redirected to `/__corvus/login`
in a browser, or receive `401` with `{"error":"login_required"}` for non-browser
requests (see [What visitors and apps get](../security/login-page.md#what-visitors-and-apps-get)).

The login page exemption does not cover browser challenges. Services that call your webhooks,
such as Stripe or GitHub, cannot solve a challenge, so do not turn on **Under attack mode** or an
**Access queue** for the n8n host, and do not add challenge rules that match `/webhook/`,
`/webhook-waiting/` or `/form/`. Every webhook would fail. See
[Challenge & under attack](../security/challenge.md).

## 5. Enable the n8n virtual patch { #virtual-patch }

Corvus ships a virtual-patch template for **CVE-2026-21858**:
**n8n form webhook content-type confusion**. It matches `POST` requests to `/form/`,
`/form-test/` and `/form-waiting/` whose `Content-Type` header contains `json` (legitimate
n8n forms submit form data, not JSON).

1. Open **Security rules** and click **Add from template**.
2. Select **n8n form webhook content-type confusion** (`CVE-2026-21858`) and apply it to
   your n8n host.
3. Start with the action set to **Log** to verify there are no false positives from
   custom integrations, then switch it to **Block**.

See [Managed signatures and virtual patches](../security/index.md#managed-signatures-and-virtual-patches).

## 6. Check that it worked { #check-that-it-worked }

Test from outside your local network (for example, mobile data):

- Opening `https://n8n.example.com/` in a browser shows the Corvus **Login page** before
  the n8n editor loads.
- Calling a production webhook works without signing in to Corvus:

  ```bash
  curl -X POST https://n8n.example.com/webhook/<your-webhook-path>
  ```

- If you publish forms, opening `https://n8n.example.com/form/<your-form-path>` loads
  the form without asking for the Corvus login page.
- In Corvus, the **Traffic monitor** shows your real public IP for both the editor and
  the webhook request.
