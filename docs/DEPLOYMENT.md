# Deploying JOTXT

JOTXT ships as one Go binary with an embedded web UI. State lives in a data
directory on the host: the SQLite database, a generated secret, and uploaded files.
This guide covers Docker, Docker Compose, native installs, backups, multi-arch
builds, TLS, and configuration.

## Quick start with the one-key installer

Linux and macOS (no repository clone needed):

```bash
curl -fsSL https://github.com/Kaiyuan/jotxt/releases/latest/download/install.sh -o install.sh
sh install.sh
```

The script detects the OS and architecture, downloads the matching release
binary (`jotxt-linux-*` or `jotxt-darwin-*`), installs it to
`~/.local/bin/jotxt`, runs the first-run setup wizard when `~/jotxt.conf` is
missing, and starts JOTXT. It never uses `sudo`.

Windows (PowerShell 5.1+ or PowerShell 7+):

```powershell
Invoke-WebRequest -UseBasicParsing -Uri https://github.com/Kaiyuan/jotxt/releases/latest/download/install.ps1 -OutFile install.ps1
powershell -ExecutionPolicy Bypass -File .\install.ps1
```

The Windows script downloads the matching release binary, installs it to
`%LOCALAPPDATA%\Programs\JOTXT\jotxt.exe`, adds that folder to the user PATH,
runs the first-run wizard when needed, and starts JOTXT in the system tray.

Open <http://localhost:58680> (or the port chosen in the wizard). See
[Native and scripted installs](#native-and-scripted-installs) for options such
as `--data-dir`, `--port`, `--no-start`, and specific release versions.

## Quick start with Docker

Requirements: Docker Engine 24+ with the Compose plugin (or `docker-compose`).

```bash
mkdir -p data
docker run -d --name jotxt --restart unless-stopped \
  -p 58680:58680 \
  -v "$PWD/data:/data" \
  --user "$(id -u):$(id -g)" \
  kaiyuan/jotxt:latest
```

Open <http://localhost:58680>. The `./data` folder is mounted at `/data`; the
database, generated `secret.key`, uploaded files, and installed plugins
(`/data/plugins`) stay there.

Useful commands:

```bash
docker logs -f jotxt                                       # follow logs
docker inspect --format '{{.State.Health.Status}}' jotxt   # health
docker stop jotxt                                          # stop (data is kept)
docker rm jotxt                                            # remove stopped container
```

To build the image from a source checkout instead, see [Docker image](#docker-image)
and use `docker compose up -d --build`.

## Docker image

The root `Dockerfile` is a multi-stage build:

1. `golang:1.27.5-alpine` compiles a static binary with
   `CGO_ENABLED=0 GOTOOLCHAIN=local go build -trimpath -ldflags="-s -w"`.
2. `alpine` provides CA certificates and timezone data, creates the non-root
   `jotxt` user (UID/GID `10001`), and copies only the binary.

Build and run manually:

```bash
docker build -t jotxt:local .

mkdir -p data
docker run -d --name jotxt \
  --restart unless-stopped \
  -p 58680:58680 \
  -v "$PWD/data:/data" \
  --user "$(id -u):$(id -g)" \
  -e JOTXT_DATA_DIR=/data \
  -e JOTXT_DB=/data/jotxt.db \
  jotxt:local
```

The image already sets `JOTXT_ADDR=:58680`, `JOTXT_DATA_DIR=/data`,
`JOTXT_DB=/data/jotxt.db`, and `JOTXT_NONINTERACTIVE=1`, so the `-e` flags above
are optional. Running with
`--user "$(id -u):$(id -g)"` keeps the host bind mount writable; without it the
container uses UID/GID `10001` and the host directory must be writable by that user
(for example `sudo chown -R 10001:10001 data`).

`HEALTHCHECK` calls `GET /api/health` every 30 seconds after a 10-second start
period. Inspect it with `docker inspect --format '{{.State.Health.Status}}' jotxt`.

### Docker Hub releases

Tagged releases publish a multi-arch image to Docker Hub:

```bash
docker pull kaiyuan/jotxt:latest
docker pull kaiyuan/jotxt:0.0.5
```

The GitHub Actions workflow `.github/workflows/release.yml` runs on `v*` tags and
pushes `linux/amd64` and `linux/arm64`. Configure `DOCKERHUB_USERNAME` and
`DOCKERHUB_TOKEN` (Read/Write access token) as repository secrets. The same run
builds the six release binaries (Linux/macOS/Windows on amd64 and arm64; the
Windows builds use `-H=windowsgui` so no console window appears) and attaches
them, `install.sh`, `install.ps1`, and `SHA256SUMS` to the GitHub Release.

## Configuration

Interactive first runs (terminal or browser) guide the user through language,
data folder, port, and region detection, and save `~/jotxt.conf` (override with
`JOTXT_CONFIG` or `-config`). Docker, CI, and other non-interactive runs without
a config file fall back to `./data` and `:58680`, so existing deployments keep
working. The config file uses simple `key=value` lines:

```ini
language=zh-CN
data_dir=/home/you/Documents/jotxt
port=58680
region=CN
accelerate=true
mirror=https://ghfast.top/https://github.com
```

The launcher commands are `jotxt` / `run` (foreground; Windows: server + tray),
`start`, `stop`, `restart`, `status`, `init` (re-run the wizard; `--web` opens the
browser setup page), `update` (semantic-version check of GitHub Releases; only
downloads when newer; restarts a running service; `--check` checks only),
`version`, and `help`. PID and logs live in the data folder as `jotxt.pid` and
`jotxt.log`.

Precedence: flags (`-addr`, `-db`, `-config`) > environment > `jotxt.conf` >
non-interactive fallback defaults.

| Variable | Default | Purpose |
| --- | --- | --- |
| `JOTXT_CONFIG` | `~/jotxt.conf` | Launcher configuration file path (`-config` overrides it). |
| `JOTXT_ADDR` | `:<port>` from config, else `:58680` | HTTP listen address (`host:port`). Use `127.0.0.1:58680` when a local reverse proxy terminates TLS. |
| `JOTXT_DATA_DIR` | `data_dir` from config, else `./data` (`/data` in the image) | Base directory for state. The Docker volume and installer use this. |
| `JOTXT_DB` | `./data/jotxt.db` (`$JOTXT_DATA_DIR/jotxt.db` when set) | Explicit SQLite database path. |
| `JOTXT_REGION` | auto-detected | Force region detection to `CN` or `GLOBAL` for the setup wizard. |
| `JOTXT_NONINTERACTIVE` | unset | Set to `1` to skip the interactive setup wizard (the Docker image sets this). |
| `JOTXT_SECRET` | generated | 32-byte AES-256-GCM key material for stored SMTP/AI secrets. If unset, JOTXT reads or creates `$JOTXT_DATA_DIR/secret.key`. Keep it stable across restarts and backups. |
| `JOTXT_ALLOW_PRIVATE_AI` | `false` | Permit AI provider endpoints on private/local networks. Leave `false` unless you intentionally connect to a LAN-hosted model; enabling it widens SSRF exposure. |
| `JOTXT_TRUST_PROXY` | `false` | Trust `X-Forwarded-For` / `X-Forwarded-Proto`. Enable only when JOTXT is reachable exclusively through your proxy. |
| `JOTXT_PORT` | `58680` | Compose-only host port interpolation; not read by the Go process. |
| `TZ` | host/container default | Optional timezone for logs, e.g. `TZ=Asia/Shanghai`. |

The server also accepts `-addr` and `-db` flags; environment variables are enough
for containers. On Windows, `install.ps1` writes `%USERPROFILE%\jotxt.conf`,
creates a `JOTXT.url` desktop shortcut during setup, and starts JOTXT in the
system tray without a console window.

## Data directory

A typical data directory after first start:

```
data/
├── jotxt.db        SQLite database (WAL mode)
├── jotxt.db-wal    write-ahead log while running
├── jotxt.db-shm    shared-memory index while running
├── secret.key      generated encryption key for stored secrets (0600)
├── files/          uploaded attachments and binary assets
└── plugins/        optional browser plugins, one folder per plugin
```

- **`jotxt.db`** holds pages, blocks, tags, users, API keys, and settings.
- **`secret.key`** encrypts stored SMTP and AI provider secrets with AES-256-GCM.
  Session and API tokens are random and hashed independently, but restoring a
  database without the matching key loses the encrypted provider/email credentials.
  Back it up, do not commit it, and keep it private.
- **`files/`** holds content stored outside SQLite (uploads). Back it up together
  with the database; the two must stay consistent.
- **`plugins/`** is created automatically. Each subfolder is a plugin with a
  `plugin.json` manifest. Plugins are browser code, not server code; see
  [`PLUGINS.md`](PLUGINS.md). Administrators can disable them without deleting
  the folders.

The runtime user needs read/write access to the whole directory. With Compose, set
`JOTXT_UID`/`JOTXT_GID` to the host user (the installer does this) or change the
directory ownership to the container user (`10001:10001`).

## Backup and restore

### Quiesced backup (recommended)

```bash
docker compose stop jotxt
tar -czf "jotxt-backup-$(date +%Y%m%d-%H%M%S).tar.gz" data
docker compose start jotxt
```

For a native install, stop the process (or its systemd unit) and archive the same
directory.

### Online backup

If downtime is not acceptable, back up the database with SQLite's online backup
command and copy `secret.key` and `files/` separately:

```bash
sqlite3 data/jotxt.db ".backup 'jotxt-live.db'"
cp data/secret.key jotxt-live.secret.key
tar -czf jotxt-files.tar.gz data/files
```

Copy the database and its `-wal`/`-shm` files together if you use a plain file copy
while the server is running. A quiesced `tar` is simpler and safer.

### Restore

```bash
docker compose stop jotxt
mv data data.before-restore
mkdir data
tar -xzf jotxt-backup-YYYYMMDD-HHMMSS.tar.gz
# Docker Compose runs as your host UID:
docker compose start jotxt
```

If you run the container as UID/GID `10001`, restore ownership as well:

```bash
sudo chown -R 10001:10001 data
```

Test restores on a second port or host before relying on them.

## Multi-arch image builds

The Dockerfile is intentionally portable and does not require BuildKit-only
syntax. The builder stage runs on the target platform, so buildx multi-arch builds
use QEMU/binfmt emulation for foreign architectures:

```bash
# Local image for the current platform
docker buildx build --load -t jotxt:local .

# Multi-arch image pushed to a registry
docker buildx build \
  --platform linux/amd64,linux/arm64 \
  -t ghcr.io/<owner>/jotxt:1.0.0 \
  --push .
```

`make docker-build` builds `jotxt:local` for the current platform. For a fast
native cross-build without emulation, use the `make cross` targets and copy the
matching binary to the NAS.

The builder defaults to `GOPROXY=https://goproxy.cn,direct` so module downloads work
behind mainland China networks. Override it when needed:

```bash
docker compose build --build-arg GOPROXY=https://proxy.golang.org,direct
# or
GOPROXY=https://proxy.golang.org,direct docker compose up -d --build
```

### Synology Container Manager

The Dockerfile no longer uses the `docker/dockerfile` frontend image or
`$BUILDPLATFORM`/`TARGETARCH`, which older Synology Docker engines reject. Build the
project from **Container Manager → Project → Create** using this `jotxt/` folder and
its `docker-compose.yml`, or over SSH:

```bash
cd /volume1/docker/jotxt
sudo docker compose up -d --build
```

If the build fails while pulling `golang:1.27.5-alpine` or `alpine:3.20`, configure a
Docker registry mirror in Container Manager or pull the images through a mirror
first. Check the NAS CPU architecture with `uname -m`:

- `x86_64` → `linux/amd64`
- `aarch64` → `linux/arm64`
- `armv7l` → older ARMv7 models are not covered by the official Go image; build the
  binary on another machine with `GOOS=linux GOARCH=arm GOARM=7` and use an ARMv7
  Alpine base image, or run JOTXT natively instead of Docker.

The Go application is pure Go (modernc SQLite, `CGO_ENABLED=0`), so native binaries
for Linux/macOS/Windows on amd64/arm64 can be produced with `make cross` (output in
`dist/`; Windows binaries use `.exe` and `-H=windowsgui`).

## Native and scripted installs

Download the one-key installer script directly from the latest GitHub Release
(no repository clone required):

```bash
curl -fsSL https://github.com/Kaiyuan/jotxt/releases/latest/download/install.sh -o install.sh
sh install.sh
```

The script supports Linux x86_64/aarch64 and macOS Intel/Apple Silicon. A
downloaded copy installs the matching release binary natively, installs it to
`~/.local/bin/jotxt`, runs the first-run setup wizard, and starts JOTXT. It
never uses `sudo`. Running `scripts/install.sh` from a source checkout can
additionally use Docker Compose when Docker is available.

```bash
sh install.sh                           # release binary + first-run wizard
sh install.sh --native                  # force native release install
sh install.sh --native --no-start
sh install.sh --data-dir /srv/jotxt --port 9090
```

| Flag | Meaning |
| --- | --- |
| `--native` | Download and run a release binary directly (the default for a downloaded script). |
| `--docker` | Build and start with Docker Compose from a source checkout (`scripts/install.sh` only). |
| `--data-dir DIR` | Data directory. Docker default: `./data`. Native runs seed the first-run wizard with this folder; without the flag the wizard defaults to `Documents/jotxt` (non-interactive fallback: `${XDG_DATA_HOME:-$HOME/.local/share}/jotxt`). |
| `--port PORT` | Host port or native first-run setup default (default 58680). |
| `--no-start` | Install/build only. Docker mode runs `compose build`; native mode prints the `init` and `start` commands. |

Native mode installs to `${JOTXT_BIN_DIR:-$HOME/.local/bin}/jotxt` and downloads
the release binary from GitHub (default repository `Kaiyuan/jotxt`). Select a
specific version or fork with environment variables:

```bash
curl -fsSL https://github.com/Kaiyuan/jotxt/releases/latest/download/install.sh -o install.sh
JOTXT_VERSION=v0.0.5 sh install.sh          # specific tag
JOTXT_REPO=owner/jotxt sh install.sh        # fork
```

When run in an interactive terminal and `~/jotxt.conf` is missing, the native
installer runs the first-run setup wizard (language first, then data folder,
port, region detection, and China acceleration) and saves `~/jotxt.conf` before
starting JOTXT in the foreground. Later launches use that config; use
`jotxt init` to change it or `jotxt start` / `stop` / `status` to manage the
background service.

### Windows one-key install

Download and run the installer script directly from the latest release in
PowerShell 5.1+ or PowerShell 7+:

```powershell
Invoke-WebRequest -UseBasicParsing -Uri https://github.com/Kaiyuan/jotxt/releases/latest/download/install.ps1 -OutFile install.ps1
powershell -ExecutionPolicy Bypass -File .\install.ps1
```

The script downloads the matching Windows release (`jotxt-windows-amd64.exe` or
`jotxt-windows-arm64.exe`, trying the GitHub mirror if direct download fails),
installs `%LOCALAPPDATA%\Programs\JOTXT\jotxt.exe`, adds that folder to the user
PATH, runs `init` when `%USERPROFILE%\jotxt.conf` is missing, and runs `start`.
Options: `-Version v0.0.5` (specific tag), `-InstallDir DIR`, `-NoStart` (install
only), `-NoPath` (do not touch the user PATH). `JOTXT_VERSION`, `JOTXT_REPO`,
`JOTXT_RELEASE_BASE_URL`, `JOTXT_BIN_DIR`, and `JOTXT_MIRROR` are also recognized.

You can also download `jotxt-windows-amd64.exe` (or arm64) from the Releases page
and double-click it. The executable uses the Windows GUI subsystem: there is no
CMD window. On first run the setup page opens in the default browser; saving it
writes `%USERPROFILE%\jotxt.conf`, creates `JOTXT.url` on the desktop pointing at
`http://127.0.0.1:<port>/`, and starts the server with a system-tray icon.
Double-click the tray icon to open JOTXT; right-click for the localized menu
**Open / Check for updates / Exit**. **Check for updates** checks GitHub Releases,
downloads a newer release through the configured mirror or directly, replaces
`jotxt.exe`, and restarts the tray process. If JOTXT was launched from cmd,
PowerShell, or Windows Terminal, CLI commands attach to that console instead of
opening a new window.

For a custom mirror, set `JOTXT_RELEASE_BASE_URL`; the installer requests:

```
${JOTXT_RELEASE_BASE_URL}/jotxt-linux-amd64
${JOTXT_RELEASE_BASE_URL}/jotxt-linux-arm64
${JOTXT_RELEASE_BASE_URL}/jotxt-darwin-amd64
${JOTXT_RELEASE_BASE_URL}/jotxt-darwin-arm64
${JOTXT_RELEASE_BASE_URL}/jotxt-windows-amd64.exe
${JOTXT_RELEASE_BASE_URL}/jotxt-windows-arm64.exe
```

The downloaded file must be an executable JOTXT binary for that OS/architecture.
GitHub releases and `make cross` use exactly these names.

To build manually instead:

```bash
CGO_ENABLED=0 GOTOOLCHAIN=local \
  go build -trimpath -ldflags="-s -w" -o jotxt .
```

Start a native install manually with the wizard or background commands:

```bash
~/.local/bin/jotxt init    # first-run setup; writes ~/jotxt.conf
~/.local/bin/jotxt start   # background service; prints URL and PID
~/.local/bin/jotxt status
~/.local/bin/jotxt stop
```

The storage environment overrides remain available for scripts and services:

```bash
JOTXT_ADDR=127.0.0.1:58680 \
JOTXT_DATA_DIR="$HOME/.local/share/jotxt" \
JOTXT_DB="$HOME/.local/share/jotxt/jotxt.db" \
~/.local/bin/jotxt
```

### Optional systemd unit

```ini
# /etc/systemd/system/jotxt.service
[Unit]
Description=JOTXT
After=network-online.target

[Service]
User=jotxt
Group=jotxt
StateDirectory=jotxt
WorkingDirectory=/var/lib/jotxt
Environment=JOTXT_ADDR=127.0.0.1:58680
Environment=JOTXT_DATA_DIR=/var/lib/jotxt
Environment=JOTXT_DB=/var/lib/jotxt/jotxt.db
Environment=JOTXT_NONINTERACTIVE=1
ExecStart=/usr/local/bin/jotxt run
Restart=on-failure
RestartSec=3
NoNewPrivileges=true
PrivateTmp=true

[Install]
WantedBy=multi-user.target
```

Create the service user once (`sudo useradd --system --home /var/lib/jotxt --shell
/usr/sbin/nologin jotxt`), then `sudo systemctl daemon-reload && sudo systemctl
enable --now jotxt`. `StateDirectory` creates `/var/lib/jotxt` with the right owner.

## Reverse proxy and TLS

Run JOTXT on loopback behind a proxy that owns certificates:

```
Internet ──TLS──> Caddy/nginx (443) ──HTTP──> JOTXT (127.0.0.1:58680)
```

Set `JOTXT_ADDR=127.0.0.1:58680` so the app is not directly exposed, and
`JOTXT_TRUST_PROXY=true` so forwarded client IPs/protocol are honoured. Only enable
proxy trust when every request really passes through the proxy.

HTTPS is also required for PWA installation and service-worker updates outside
`localhost`. Serve `/sw.js` and `/manifest.webmanifest` from the same origin, and do
not cache `/sw.js` at the proxy.

For Docker, keep JOTXT listening on `:58680` inside the container and bind the host
port to loopback instead, for example
`ports: ["127.0.0.1:58680:58680"]` in a local Compose override.

### Caddy

```caddyfile
notes.example.com {
    encode zstd gzip
    reverse_proxy 127.0.0.1:58680
}
```

Caddy obtains and renews certificates automatically and forwards
`X-Forwarded-For`/`X-Forwarded-Proto`.

### nginx

```nginx
server {
    listen 443 ssl http2;
    server_name notes.example.com;

    ssl_certificate     /etc/letsencrypt/live/notes.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/notes.example.com/privkey.pem;

    client_max_body_size 32m;

    location = /api/events {
        proxy_pass         http://127.0.0.1:58680;
        proxy_http_version 1.1;
        proxy_set_header   Host              $host;
        proxy_set_header   X-Real-IP         $remote_addr;
        proxy_set_header   X-Forwarded-For   $proxy_add_x_forwarded_for;
        proxy_set_header   X-Forwarded-Proto $scheme;
        proxy_buffering    off;
        proxy_cache        off;
        proxy_read_timeout 3600s;
    }

    location / {
        proxy_pass         http://127.0.0.1:58680;
        proxy_http_version 1.1;
        proxy_set_header   Host              $host;
        proxy_set_header   X-Real-IP         $remote_addr;
        proxy_set_header   X-Forwarded-For   $proxy_add_x_forwarded_for;
        proxy_set_header   X-Forwarded-Proto $scheme;
        proxy_read_timeout 60s;
    }
}
```

Obtain certificates with your usual ACME client (for example Certbot). The web
clipper uses `fetch` to the JSON API, not WebSockets, so no upgrade headers are
required. The app uses Server-Sent Events at `/api/events` for live cross-device
refresh; disable proxy buffering and allow a long read timeout for that path. If you
add extra proxy rules, preserve the `Authorization` request header and the CORS
response headers used by `/api/extension/v1/*`; the extension calls the server
cross-origin from a `chrome-extension://` page.

## First-run admin setup

1. Start JOTXT and open the server URL (for example <http://localhost:58680>).
2. On a fresh data directory, the setup screen asks you to create the first admin
   account. Do this immediately, before exposing the instance to the internet.
3. Sign in, then open **Settings → API** (or the account/security area) and create an
   API key named for your device, e.g. `web-clipper`.
4. Copy the key once. Install [JOTXT Web Clipper from the Chrome Web Store](https://chromewebstore.google.com/detail/jotxt-web-clipper/fjhfodkpakmldpbccfeilnophklciifa) or [Firefox Add-ons](https://addons.mozilla.org/zh-CN/firefox/addon/jotxt-web-clipper/) (or load the sibling `jotxt-extension/` folder unpacked/temporarily for development), open its
   settings, set the Service URL (e.g. `https://notes.example.com`) and the API key,
   then press **Test connection**.
5. Keep the admin password in a password manager and revoke unused API keys from
   the same settings screen.

If you restore an existing data directory, the admin account and API keys come from
the backup; use `secret.key` from the same backup so credentials remain valid.

## Upgrades and operations

```bash
# Docker Compose
docker compose stop jotxt
tar -czf "jotxt-pre-upgrade-$(date +%F).tar.gz" data
docker compose build --pull
docker compose up -d

# Native
# stop the process/unit, replace the binary, restart
```

- Back up before upgrades; migrations may not be reversible.
- Watch `docker compose logs -f jotxt` after an upgrade and confirm
  `/api/health` returns `{"ok":true,...}`.
- Keep `secret.key`, the database, and `files/` together when moving hosts.
- To move one account between servers without copying the database, open
  Settings → Account and export the notes archive, then import the ZIP on the
  destination account. The archive contains portable Markdown, attachments,
  and a manifest; importing never overwrites existing notes.
- Serve over HTTPS for any non-local deployment; API keys are bearer credentials.
- Restrict the data directory to the service user (`chmod 700 data`) and never
  commit it. `data/`, `dist/`, and database files are already ignored by Git.

## Security operations

- Create the administrator immediately on first start; the setup endpoint is
  disabled once an active administrator exists.
- Registration has two independent controls: open registration and
  invitation-only registration. Invitation links work even when open registration
  is disabled, and every invitation is one-time and expiring.
- Sessions use HttpOnly, SameSite=Lax cookies; state-changing browser requests need
  the `jotxt_csrf` cookie value in `X-CSRF-Token`. Proxy or CDN rules must preserve
  that header and must not cache authenticated API responses.
- Login attempts are limited per IP and locked with exponential backoff per account.
  Keep the reverse proxy's real-client-IP headers intact and set
  `JOTXT_TRUST_PROXY=true` only when JOTXT is reachable exclusively through it.
- API keys are shown once, stored hashed, revocable, and limited to
  `/api/extension/v1/*`. Create a separate key per device and revoke unused keys.
- SMTP passwords and AI API keys are encrypted with `secret.key`; the admin API
  returns only a `set` flag, never the secret.
- AI endpoints on loopback/private networks are blocked by default. Enable
  **Allow private AI endpoints** or `JOTXT_ALLOW_PRIVATE_AI` only for intentional
  self-hosted models; doing so allows server-side requests to private addresses.
- Uploads accept JPEG/PNG/WebP/GIF only, capped at 8 MB, and are stored under
  `data/files/<user-id>/` with random names. Back up `files/` with the database.
- Public pages are read-only and escape all note content. Disabling public notes in
  the admin access panel makes existing public URLs return 404.
- Watch the admin audit log for unexpected logins, API-key creation, uploads,
  settings changes, and destructive actions.

