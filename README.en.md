# codebuddy-cli-proxy

[简体中文](README.md) | **English** | [Русский](README.ru.md)

A zero-dependency, single-binary pure Go **clean reverse proxy gateway for CodeBuddy CLI `2.192.0`**, with a built-in lightweight Web console (featuring account quota progress bars, reusable custom dropdowns, and light/dark themes).

## Screenshots

> The screenshots below were generated using local mock data and contain no real accounts or credentials.

### Account Queue
![Account Queue](docs/screenshots/accounts.en.png)

### Live Requests
![Live Requests](docs/screenshots/requests.en.png)

## Key Features

- **No Desktop / VSCode Legacy Baggage**: No desktop check-in, growth tasks, cat travel, web punch-in, or remote `/v3/config` desktop catalog fetching anywhere in the repo; ships with a minimal static model catalog.
- **Header-by-Header Alignment with `@tencent-ai/codebuddy-code@2.192.0`**:
  - All first-party requests consistently send `X-Client-Version: 2.192.0`, `X-Client-Platform: linux|windows|macos` (the token refresh endpoint no longer sends `cli`), and `X-Client-Product: CodeBuddy`.
  - Chat requests include `X-Feature-Module: cli_local`, `X-Agent-Core: agent-cli`, OpenAI Node SDK `7.39.0` headers (wire lowercase `x-stainless-*`), compact JSON + `gzip`, `cache_retention: "long"`, and `extra_vars.harnessMetadata`.
  - **TuringShield Anti-Ban Strategy**: Defaults to the **Linux profile** (the official `vendor/turing/` directory contains no Linux binary, so `X-Device-Token` and `X-Device-Token-Error` are naturally omitted, preventing linked bans from sharing a host Turing token across accounts). Win/Mac profiles fall back to `X-Device-Token-Error: -100005` when an account does not have its own token.
  - **`rW` Allowlist**: `X-Device-Id`, `X-Channel-Device-Id`, and `X-Device-Name` are never sent on chat, token refresh, or billing endpoints.
- **Strong Isolation & Blast-Radius Control**:
  - Dedicated `*http.Transport` per account (no cross-account TCP/TLS connection reuse), with support for HTTP/HTTPS and built-in RFC 1928/1929 SOCKS5/SOCKS5h proxy slots (including sticky `{uid}` placeholders).
  - Default per-account concurrency limit of `3`; upon encountering `403 / 11140`, the account is immediately persisted as disabled and dispatch for the same region is paused to prevent cascading bans.
  - Zero automatic credit/balance polling at runtime (on `402 / 14018`, the account automatically cools down and rotates). Bulk balance checks have been removed from the console; manual single-account checks against the non-CLI billing endpoint require explicit confirmation (`confirmNonCLI: true`) and enforce a `10-minute` per-account cooldown.
  - Lossless import of `clean`, `86json`, and `workbuddy-accounts` JSON exports from `account-oauth-hub`.
- **Zero External Dependencies**: Relies solely on the Go 1.22 standard library, compiles into a single binary, and embeds frontend static assets via `embed.FS`.

## Quick Start

```bash
go test ./...
go build -o codebuddy-cli-proxy .
./codebuddy-cli-proxy --addr 127.0.0.1:8790 --data-dir ./data
```

### Local Development (Hot Reload)

```bash
./scripts/dev.sh
```

- Automatically looks up `air` in `PATH` or `$(go env GOPATH)/bin/air`, and runs `go install github.com/air-verse/air@latest` if missing (without modifying `go.mod`).
- Editing `.go` / `.mjs` files automatically rebuilds and restarts the backend; frontend assets are served directly from disk via `--web-dir ./web`, so refresh the browser after editing files under `web/`.
- Override listen address and data directory via `DEV_ADDR` and `DEV_DATA_DIR` (defaults: `127.0.0.1:8790` / `./data`).

- Console: `http://127.0.0.1:8790/` (initial default password is `admin`; the auto-generated initial API key is printed in startup logs)
- OpenAI API: `http://127.0.0.1:8790/v1` (supports `GET /v1/models`, `POST /v1/chat/completions` streaming/non-streaming + Tool Call + reasoning content)
- Health check: `GET /health`

## Environment Variables

| Variable | Description | Default |
| --- | --- | --- |
| `PORT` / `CCP_LISTEN_ADDR` | Listen address | `127.0.0.1:8790` |
| `CCP_DATA_DIR` | Persistent data directory (`config.json` + `accounts/`) | `./data` |
| `CCP_PANEL_PASSWORD` | Override console login password | `admin` (first run) |
| `CCP_CN_CHAT_UPSTREAM` | Override CN upstream base URL | `https://copilot.tencent.com` |
| `CCP_UPDATE_REPO` | Override GitHub repository (`owner/repo`) for update checks | `hey-yx/codebuddy-cli-proxy` |
| `CCP_DISABLE_SELF_UPDATE` | Set to `1` to disable in-place self-updates | `0` |
| `GITHUB_TOKEN` | Optional; raises GitHub Releases API rate limits | empty |

## Updates & Releases

- Check the current build version: `./codebuddy-cli-proxy --version` (or `-v`).
- Under **Settings & Access → About** in the console, you can manually check for updates, opt in to daily automatic checks (off by default), choose the update network proxy (direct / system proxy / existing proxy slot), optionally enter a read-only **GitHub Token (Personal Access Token)** (switches from the anonymous 60 req/hr limit to a personal 5,000 req/hr quota on shared IPs; no scopes required), and view release notes.
- **Single-binary deployment**: When a new version is found, click **Update now** to automatically verify `SHA256SUMS.txt`, safely extract the archive, run a `--version` preflight check, atomically back up and replace the binary, and restart in place.
- **Docker / read-only directory deployment**: Automatically detected; in-place replacement is disabled and the console shows `docker compose pull && docker compose up -d` instead.
- **Publishing a release**: Push a Git tag such as `v0.2.0` to trigger GitHub Actions (`.github/workflows/release.yml`), which runs tests, builds binaries for 6 platforms, generates `SHA256SUMS.txt`, and publishes a GitHub Release.

## References & Credits

- **UI Reference**: WorkBuddy Manager
- **Core Proxy Runtime Reference**: WorkBuddy2 API-Hub (customized here with strict CLI `2.192.0` protocol alignment, removal of desktop baggage, and multi-account isolation)
