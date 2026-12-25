# JOTXT

![2026-12-15-jotxt](https://kaiyuan.github.io/jotxt/screenshots/2026-12-15-jotxt.png)

**Just jot it down.**

JOTXT is a quiet, self-hosted, multi-user notes workspace with a block editor, private workspaces, public notes, AI assistance, and a browser clipper. The server is a single Go binary; the authenticated interface is Vue 3 running directly in the browser. Public note pages are rendered by Go for instant, crawlable reading. There is no Node.js runtime, no bundler, and no frontend build step.

**Project site:** <https://kaiyuan.github.io/jotxt/>

**License:** [GPL-3.0-or-later](LICENSE)

**Changelog:** [CHANGELOG.md](CHANGELOG.md)

**User guide:** [Online guide · 5 languages](https://kaiyuan.github.io/jotxt/usage.html) · [Markdown English](docs/USAGE.md) · [简体中文](docs/USAGE.zh-CN.md)

**Browser extension:** [Chrome Web Store](https://chromewebstore.google.com/detail/jotxt-web-clipper/fjhfodkpakmldpbccfeilnophklciifa) · [Firefox Add-ons](https://addons.mozilla.org/zh-CN/firefox/addon/jotxt-web-clipper/) · [Source on GitHub](https://github.com/Kaiyuan/jotxt-extension)

![JOTXT home](https://kaiyuan.github.io/jotxt/screenshots/home-light.png)

## Highlights

- **One binary, one database, one data folder.** Go `net/http` serves the embedded app and API over a single SQLite database (WAL mode). Uploads and the generated encryption key live beside it in the data folder.
- **Real accounts and roles.** First-run setup creates the administrator. Sessions use HttpOnly cookies and CSRF protection; passwords use Argon2id; login and API traffic are rate-limited.
- **Administration.** Manage users, roles, status, AI quotas, invitations, SMTP settings, AI defaults, public access, backups, Trash purging, and all pages from `/admin`.
- **Private by default, public by choice.** Each note can be published under its owner's URL, e.g. `/u/alice/reading-notes`. The site root always shows the sign-in page to visitors, never a public feed. Public pages follow the visitor's light or dark preference and include a five-language switcher that remembers the choice.
- **Folders and live sync.** Organize pages into folders in the sidebar or from the page menu; folders and Unfiled start collapsed, single-click expands or collapses them, and the state syncs to the account across devices. Double-click a folder to open its cover-card view, or click the **Pages** heading for an All pages manager where notes can be dragged onto folders to recategorize them. The browser clipper can save directly into a folder. Open pages refresh as soon as another device saves, using Server-Sent Events.
- **Note tabs and split panes.** Open several notes at once in a persistent tab strip. Each note keeps its own blocks, autosave, and undo history; on wide screens, open notes sit side by side in a responsive multi-column pane layout (configurable from 1 to 4 panes in Settings → Appearance → Layout), and clicking a pane switches the active tab. On narrower screens the active note uses the full editor area. The tab list is restored after a reload.
- **Statistics.** A sidebar Statistics page shows page, word, block, and writing-streak metrics, a words chart, tag distribution, a month calendar with a daily agenda, and a sixteen-week activity heatmap.
- **Choose your daily page.** Use the page actions menu to set any note as the account's daily page; the sidebar Daily Jots shortcut, Home composer, and Quick Jot follow that choice and sync it across devices.
- **Templates and a picker for every new note.** Sixteen start points cover meetings, journals, weekly and monthly reviews, article and lecture notes, 1:1s, decisions, brainstorms, trips, habits, research, and incident postmortems. Every “new note” action opens a searchable picker with a folder choice; existing databases receive newly added templates once without overwriting edited ones.
- **Your own templates, portable across servers.** Turn any page into a private template from the page menu, or create one from the template gallery. Templates can be exported as JSON and imported into another JOTXT installation, with validation and sanitization on the way in.
- **Your notes are yours to take.** Account settings can export every note as a ZIP of plain Markdown files plus attachments and a `jotxt.notes` manifest. The Markdown and relative attachment links open directly in Obsidian, Joplin, or any other editor, while the manifest restores every block losslessly when the archive is imported into another JOTXT server. A ZIP of Markdown files or a single Markdown document from another notes app can also be imported; folders are recreated, attachments are copied into the account, and imported notes stay private by default.
- **Plugins in the data folder.** Drop a folder into `data/plugins/<id>/` with a `plugin.json` manifest and a browser ES module. Plugins can add command-palette entries, mount controls into the top bar, listen for app events, read and write pages through the API, and register template packs. Administrators can review and enable or disable each plugin from `/admin`.
- **Bring your own AI.** Users can connect OpenAI, Anthropic, Gemini, DeepSeek, Moonshot, Zhipu, Qwen, Baidu, Doubao, xAI, Mistral, Groq, OpenRouter, Ollama, or any OpenAI-compatible endpoint. Keys are encrypted server-side. Administrators can set defaults, a system key, and monthly quotas.
- **Browser clipper.** [JOTXT Web Clipper](https://chromewebstore.google.com/detail/jotxt-web-clipper/fjhfodkpakmldpbccfeilnophklciifa) is available on the **Chrome Web Store** and **[Firefox Add-ons](https://addons.mozilla.org/zh-CN/firefox/addon/jotxt-web-clipper/)** (source: [`Kaiyuan/jotxt-extension`](https://github.com/Kaiyuan/jotxt-extension)). The Manifest V3 extension for Chrome, Edge, and Firefox saves the current page or selection into JOTXT using a personal API key. Clips are converted into native note blocks — headings, lists, quotes, code, dividers, images, and video — and downloaded media is stored in the data folder instead of being hotlinked.
- **Five interface languages.** English, Simplified and Traditional Chinese, Japanese, and Korean for the app, authentication, settings, admin, and public-page chrome. Notes themselves are never rewritten, and the language choice follows the account across devices.
- **Guided first-run setup and service commands.** The first launch asks for the interface language first, then walks through the data folder, port, and automatic China/global region detection (with an optional China acceleration mode) in the chosen language. Settings are saved to `~/jotxt.conf`; `jotxt start`, `stop`, `restart`, `status`, `init`, and `update` manage the background service, and `update` only downloads a newer GitHub release.
- **Windows desktop app and one-key installer.** On Windows the single `jotxt.exe` runs without a console window, shows a system-tray icon (double-click to open; right-click **Open / Check for updates / Exit**), runs the setup wizard in the terminal or browser, and creates a `JOTXT.url` desktop shortcut pointing at the local port. The downloadable `install.ps1` script installs and launches it in one step.
- **Docker and native deployment.** Multi-stage Dockerfile, Compose volume for the data folder, and downloadable installers for Linux/macOS (`install.sh`) and Windows (`install.ps1`).
- **Installable PWA.** A manifest, service worker, offline shell, maskable icons, and standalone display mode let phones and tablets install JOTXT as an app. The mobile viewport locks page scaling; text size remains adjustable in Settings. On phones and tablets, dark mode uses a true-black OLED palette with soft-grey text and quiet primary actions.
- **Warm, cool, or grayscale, light or dark.** Settings → Appearance offers the original warm paper palette (charcoal, ivory, sand), a cool slate-and-mist palette with an ice-blue accent, and a graphite grayscale palette. All three work in light, dark, system, desktop, and OLED mobile modes; the palette and the rich-text/plain-text editing mode are saved to your account and synced across devices.
- **Block editor with Markdown.** Text, headings, to-dos, bulleted/numbered lists, quotes, callouts, code, dividers, images, video, and tables, with slash commands, drag-and-drop, and undo/redo. Existing blocks can change format from their **Turn into** menu or the sticky **format bar**, which also applies **bold**, *italic*, ~~strikethrough~~, `inline code`, and links to the selection. Inline Markdown renders while editing new text-block content too. Switch the editor to **Plain text** mode from the format bar or Settings → Appearance to show and edit raw Markdown source without automatic formatting; the choice syncs to your account. Code blocks have an editable language picker that accepts custom language names and live syntax highlighting for JavaScript, TypeScript, Python, Go, Java, C/C++/C#, JSON, YAML, HTML, CSS, SQL, Shell, and Markdown. Every block is editable: media and web clips have inline captions, web clips can be converted to blocks, and dividers expose a style control. Drag selection spans blocks for copy, cut, delete, and typing replacement. Pressing Enter while adding a tag keeps the tag input open and focused so several tags can be entered in a row. Paste a Markdown document or a whole HTML article and JOTXT splits headings, paragraphs, lists, tasks, quotes, code fences, tables, and media into separate blocks. Any image already in the note can be chosen as the cover from the cover picker.

## Markdown support

Notes store Markdown source in each block. The editor renders inline Markdown while you type and serializes the result back to Markdown, so it stays portable and exports cleanly.

- **Inline:** `**bold**`, `*italic*`, `~~strikethrough~~`, `` `inline code` ``, `[links](https://example.com)`, autolinks, and backslash escapes.
- **Blocks:** headings, bulleted and numbered lists, task lists, quotes, fenced code, dividers, GFM tables, and Markdown images.
- **Paste:** paste a Markdown document or an HTML article; headings, paragraphs, lists, tasks, quotes, code fences, tables, images, and videos become separate blocks. Plain text without blank lines is split at sentence boundaries.
- **Tables:** type `/table` for a GFM table, or paste one. The table block has an explicit source editor.
- **Shortcuts:** `Ctrl`/`Cmd` + `B` bold, `I` italic, `Shift` + `X` strikethrough, `E` inline code, `K` link.
- **Safety:** raw HTML is escaped, and links are limited to http(s), `mailto:`, and relative URLs. Public pages render the same Markdown subset.

## Screenshots

| Editor | Template gallery |
| --- | --- |
| ![Editor in light mode](https://kaiyuan.github.io/jotxt/screenshots/editor-light.png) | ![Template gallery](https://kaiyuan.github.io/jotxt/screenshots/templates-light.png) |

| Dark mode | Command palette |
| --- | --- |
| ![Home in dark mode](https://kaiyuan.github.io/jotxt/screenshots/home-dark.png) | ![Search palette](https://kaiyuan.github.io/jotxt/screenshots/palette-light.png) |

| Mobile home | Mobile editor |
| --- | --- |
| ![Mobile home](https://kaiyuan.github.io/jotxt/screenshots/mobile-home.png) | ![Mobile editor](https://kaiyuan.github.io/jotxt/screenshots/mobile-editor.png) |

## Quick start

Requirements: Go 1.27.5 or newer for native builds. Node.js is not required.

```bash
GOTOOLCHAIN=local go build -o jotxt .
./jotxt
```

On first run the terminal wizard asks for the interface language first, then continues in that language: the data folder (default `Documents/jotxt`), port (default `58680`), automatically detected region (`CN` or `GLOBAL`), and whether to enable China acceleration for Go module proxies and release downloads. It saves `~/jotxt.conf` (override with `JOTXT_CONFIG` or `-config`) and creates the data folder. On a console-less Windows launch the same wizard opens in the default browser instead. Open the printed URL, e.g. <http://127.0.0.1:58680>, and create the administrator with a username, email, and password; the existing demo pages are assigned to that account.

Legacy `-addr`, `-db`, and `JOTXT_ADDR` / `JOTXT_DATA_DIR` / `JOTXT_DB` overrides still work. Docker and other non-interactive runs without a config file keep the historical `./data` and `:58680` defaults.

### Launcher commands

Run `jotxt` with no command (or `jotxt run`) to run in the foreground. On Windows this starts the server plus the system-tray icon and never opens a CMD window.

| Command | What it does |
| --- | --- |
| `jotxt` / `jotxt run` | Run in the foreground (Windows: server + tray icon). Runs first-run setup if `~/jotxt.conf` is missing. |
| `jotxt start` | Start in the background, wait for `/api/health`, and print the URL and PID. Logs go to `<data folder>/jotxt.log`. |
| `jotxt stop` | Stop the background JOTXT process recorded in `<data folder>/jotxt.pid`. |
| `jotxt restart` | Stop and start again. |
| `jotxt status` | Show version, running state, PID, URL, data folder, and log path. |
| `jotxt init` | Re-run the setup wizard. `jotxt init --web` opens the browser setup page. |
| `jotxt update` | Check GitHub for the latest release and download/install only when it is newer; restarts a running service. `jotxt update --check` only checks. |
| `jotxt version` / `jotxt help` | Print the version or command help. |

On Windows the tray menu contains **Open**, **Check for updates**, and **Exit** in the chosen interface language (double-clicking the icon also opens the app). Completing the setup wizard creates a `JOTXT.url` desktop shortcut pointing at `http://127.0.0.1:<port>/`. When China acceleration is enabled, updates try the GitHub release mirror first and fall back to direct GitHub downloads.

### Docker Compose

```bash
services:
  jotxt:
    # build:
      # context: .
      # args:
        # GOPROXY: "${GOPROXY:-https://goproxy.cn,direct}"
        # VERSION: "${VERSION:-0.0.6}"
    image: kaiyuan/jotxt:latest
    # Defaults are 58680:58680 and ./data:/data; the installer can override them.
    ports:
      - "${JOTXT_PORT:-58680}:58680"
    volumes:
      - "${JOTXT_DATA_DIR:-./data}:/data"
    # Plugins live in ${JOTXT_DATA_DIR:-./data}/plugins/<id>/ and are picked up
    # without rebuilding the image or restarting the container.
    environment:
      JOTXT_ADDR: ":58680"
      JOTXT_DATA_DIR: /data
      JOTXT_DB: /data/jotxt.db
    # Run as the host user so the bind-mounted ./data directory stays writable
    # on Linux. Override JOTXT_UID/JOTXT_GID if needed; the installer sets them.
    user: "${JOTXT_UID:-1000}:${JOTXT_GID:-1000}"
    restart: unless-stopped
    network_mode: bridge
    healthcheck:
      test: ["CMD", "wget", "-qO-", "http://127.0.0.1:58680/api/health"]
      interval: 30s
      timeout: 5s
      retries: 3
      start_period: 10s

```

```bash
mkdir -p data
JOTXT_UID="$(id -u)" JOTXT_GID="$(id -g)" docker compose up -d --build
```

Open <http://localhost:58680>. The `./data` folder is mounted at `/data`; the database, generated `secret.key`, uploaded files, and installed plugins (`/data/plugins`) stay there.

The Dockerfile is compatible with Synology Container Manager and older Docker engines. Go modules default to `GOPROXY=https://goproxy.cn,direct`; override with `GOPROXY=https://proxy.golang.org,direct docker compose up -d --build` if preferred.

Prebuilt images are published on Docker Hub:

```bash
docker pull kaiyuan/jotxt:latest
```

### Releases and automatic publishing

Push a tag such as `v0.0.6` and GitHub Actions will:

1. Build and push a multi-arch Docker image (`linux/amd64`, `linux/arm64`) to `kaiyuan/jotxt` with tags `0.0.6` and `latest`.
2. Build `jotxt-linux-amd64`, `jotxt-linux-arm64`, `jotxt-darwin-amd64`, `jotxt-darwin-arm64`, `jotxt-windows-amd64.exe`, and `jotxt-windows-arm64.exe` (the Windows builds use the GUI subsystem so no CMD window appears).
3. Attach the binaries, `install.sh`, `install.ps1`, and `SHA256SUMS` to the GitHub Release for that tag.

The workflow is `.github/workflows/release.yml`. It needs two repository secrets:

- `DOCKERHUB_USERNAME` — Docker Hub account name (`kaiyuan`)
- `DOCKERHUB_TOKEN` — Docker Hub access token with Read/Write permission

The binary version is injected from the tag (`v0.0.6` → `0.0.6`). Download the installer script directly from the release and choose a version if needed:

```bash
curl -fsSL https://github.com/Kaiyuan/jotxt/releases/latest/download/install.sh -o install.sh
JOTXT_VERSION=v0.0.6 sh install.sh
# or automatically use the latest release
sh install.sh
```

`JOTXT_REPO` defaults to `Kaiyuan/jotxt`; override it for forks.

### One-key installers

Linux/macOS — download the installer script from the release link and run it without cloning the repository:

```bash
curl -fsSL https://github.com/Kaiyuan/jotxt/releases/latest/download/install.sh -o install.sh
sh install.sh                                    # release binary + first-run wizard
sh install.sh --data-dir /srv/jotxt --port 9090  # optional overrides
```

The downloaded script installs the matching release binary to `~/.local/bin/jotxt` and seeds the first-run setup wizard defaults from `--data-dir` and `--port`, saves the chosen values to `~/jotxt.conf`, and runs JOTXT in the foreground (the printed `start` command runs it in the background). `--no-start` installs only and prints the `init` / `start` commands. Running `scripts/install.sh` from a source checkout can additionally use Docker Compose when Docker is available; a downloaded copy installs natively.

On Windows, download and run the PowerShell installer script:

```powershell
Invoke-WebRequest -UseBasicParsing -Uri https://github.com/Kaiyuan/jotxt/releases/latest/download/install.ps1 -OutFile install.ps1
powershell -ExecutionPolicy Bypass -File .\install.ps1
```

It downloads the matching release binary to `%LOCALAPPDATA%\Programs\JOTXT\jotxt.exe`, adds that folder to your user PATH, runs the first-run wizard when `%USERPROFILE%\jotxt.conf` is missing, starts JOTXT in the system tray, and creates the desktop shortcut after the wizard. `-NoStart` installs only. You can also download `jotxt-windows-amd64.exe` (or `jotxt-windows-arm64.exe`) directly from the [Releases](https://github.com/Kaiyuan/jotxt/releases) page and double-click it; the wizard opens in your browser and then the tray icon appears.

See [`docs/DEPLOYMENT.md`](docs/DEPLOYMENT.md) for Docker, systemd, Caddy/nginx TLS, multi-arch builds, backups, and restore.

### Install as a mobile app

Serve JOTXT over HTTPS (or use `localhost`), open it in Chrome/Safari, and choose **Add to Home Screen / Install app**. The manifest uses standalone display, the service worker caches the app shell assets, and an offline page is shown when the server is unreachable.

## Configuration

The setup wizard writes `~/jotxt.conf` (or `JOTXT_CONFIG` / `-config PATH`). It is a simple `key=value` file:

```ini
# JOTXT configuration
language=zh-CN
data_dir=/home/you/Documents/jotxt
port=58680
region=CN
accelerate=true
mirror=https://ghfast.top/https://github.com
```

- `language` — `en`, `zh-CN`, `zh-TW`, `ja`, or `ko`.
- `data_dir` — base folder for the database, `secret.key`, uploaded `files/`, and plugins; the wizard default is `Documents/jotxt`.
- `port` — local listening port (default `58680`).
- `region` — `CN` or `GLOBAL`; detected from the network, timezone/locale, or `JOTXT_REGION`.
- `accelerate` — China acceleration (Go proxy and GitHub release download mirror).
- `mirror` — release mirror prefix (default `https://ghfast.top/https://github.com`).

Precedence is flags (`-addr`, `-db`, `-config`) over environment variables over `jotxt.conf` over the non-interactive fallback (`./data`, `:58680`). Docker and non-interactive runs without a config file behave as before.

| Flag | Environment variable | Default | Purpose |
| --- | --- | --- | --- |
| `-config PATH` | `JOTXT_CONFIG` | `~/jotxt.conf` | Configuration file path |
| `-addr` | `JOTXT_ADDR` | `:<port>` from config, else `:58680` | HTTP listen address |
| `-db` | `JOTXT_DB` | `$JOTXT_DATA_DIR/jotxt.db` | SQLite database path |
| — | `JOTXT_DATA_DIR` | `data_dir` from config, else `./data` | Base folder for the database, `secret.key`, and `files/` |
| — | `JOTXT_REGION` | auto-detected | Force the setup wizard region: `CN` or `GLOBAL` |
| — | `JOTXT_NONINTERACTIVE` | unset | Set to `1` to never run the interactive wizard (used by the Docker image and CI) |
| — | `JOTXT_SECRET` | generated | 32-byte hex/base64 key used to encrypt stored SMTP and AI secrets. If unset, JOTXT creates `<data>/secret.key` (0600). |
| — | `JOTXT_ALLOW_PRIVATE_AI` | `false` | Allow AI endpoints on loopback/private networks. Prefer the admin toggle for intentional local models. |
| — | `JOTXT_TRUST_PROXY` | `false` | Trust `X-Forwarded-For` / `X-Forwarded-Proto` behind a reverse proxy. |

The server creates the data directory, the SQLite database, and `files/` on startup. The launcher also stores `jotxt.pid` and `jotxt.log` in the data directory.

### Data folder and backup

```text
data/
├── jotxt.db        SQLite database (WAL mode)
├── jotxt.db-wal    write-ahead log while running
├── jotxt.db-shm    shared-memory index while running
├── secret.key      encryption key for stored AI/SMTP secrets (0600)
└── files/          uploaded images and attachments, grouped by user ID
```

Back up the whole folder, including `secret.key`; without it, encrypted AI/SMTP credentials cannot be decrypted. The admin data page can download a consistent SQLite snapshot, and the deployment guide covers quiesced `tar` backups and restore.

## Using JOTXT

The complete walkthrough with screenshots — workspace basics, the browser extension, API automation, and an iOS Shortcuts recipe — is available on the **[online User Guide](https://kaiyuan.github.io/jotxt/usage.html)** in English, Simplified Chinese, Traditional Chinese, Japanese, and Korean, and in Markdown ([English](docs/USAGE.md) · [简体中文](docs/USAGE.zh-CN.md)). This section is a quick overview.

### Workspace basics

![JOTXT workspace home](https://kaiyuan.github.io/jotxt/screenshots/usage-workspace.png)

- The first visitor creates the administrator account. Registration is controlled from **Admin**: open registration, invitation links, or both disabled.
- **New page** (or `⌘N` / `Ctrl+N`) opens the template picker or a blank note. Opening another note keeps the current one in a tab; on wide screens, open notes are shown in columns side by side. The block editor covers text, headings, lists, to-dos, quotes, callouts, code, dividers, images, video, web clips, and tables, with slash commands, Markdown input, drag handles, and cross-block selection.
- Code blocks have an **editable language picker**: presets get live syntax highlighting and custom language names are preserved with plain-text rendering.
- Organize with folders and tags, search with `⌘K` / `Ctrl+K`, restore from Trash, save reusable templates, publish notes at `/u/{username}/{slug}`, and export or import every note as Markdown plus a lossless `jotxt.notes` manifest.
- Preferences (theme, palette, language, width, text size, reduced motion, sidebar state) are stored on the account and synced across devices.

![JOTXT editor](https://kaiyuan.github.io/jotxt/screenshots/usage-editor.png)

### Files and statistics

- **Files** in the sidebar is the account storage manager, with a remembered Grid/List switch. Grid cards show image thumbnails, file-type labels, size, usage, and note references; unused files can be removed in one confirmed action.
- The editor's **Insert file** picker reuses stored files and also accepts local uploads from the computer (choose or drop multiple files, up to 32 MB each). Images and videos become media blocks, while other files become Markdown links. Each note shows an **Attachments** list at the bottom with a quick preview for images, video, audio, PDFs, and text files; unsupported or active file types offer a safe download instead. Deleting a note can optionally clean up files used only by it.
- **Statistics** shows pages, words, blocks, writing streak, a words chart, tag distribution, a month calendar with a daily agenda, and a sixteen-week activity heatmap.

| Files grid | Statistics |
| --- | --- |
| ![Files view](https://kaiyuan.github.io/jotxt/screenshots/usage-files.png) | ![Statistics view](https://kaiyuan.github.io/jotxt/screenshots/usage-stats.png) |

### Private and public notes

- Every page is private by default.
- Open the page menu (⋯) and choose **Make public** to publish it. JOTXT creates a stable slug such as `/u/alice/reading-notes`.
- The public profile at `/u/alice` lists only that user's public pages. Visitors can browse by folder or tag through the taxonomy chips and URLs such as `/u/alice?folder=…` and `/u/alice?tag=…`.
- Visitors never see a public feed on `/`; the root shows the sign-in page unless already authenticated.
- Administrators can disable public notes globally in **Admin → Users → Access**. Existing public URLs then return 404.

### AI

1. Open **Settings → AI**.
2. Choose a provider preset or **Custom** for any OpenAI-compatible endpoint.
3. Set the base URL and model, paste your API key, enable AI, and save.
4. Use **Test connection**, then open **AI assist** from the editor toolbar to summarize, improve, or continue the current page.

Administrators can set a default provider, model, system key, monthly quota, and whether private-network AI endpoints are allowed. Per-user quotas override the default (`-1` uses the default, `0` is unlimited).

### Browser extension (JOTXT Web Clipper)

The Manifest V3 extension for Chrome, Edge, and Firefox clips the current page or a selected passage into native JOTXT blocks, including downloaded images and video. It is published on the **[Chrome Web Store](https://chromewebstore.google.com/detail/jotxt-web-clipper/fjhfodkpakmldpbccfeilnophklciifa)** for Chrome and Edge and on **[Firefox Add-ons](https://addons.mozilla.org/zh-CN/firefox/addon/jotxt-web-clipper/)** for Firefox.

1. Open **Settings → API** in JOTXT and choose **Generate key** (the full key is shown once).
2. Chrome/Edge: install [JOTXT Web Clipper from the Chrome Web Store](https://chromewebstore.google.com/detail/jotxt-web-clipper/fjhfodkpakmldpbccfeilnophklciifa) and choose **Add to Chrome**. Firefox: install [JOTXT Web Clipper from Firefox Add-ons](https://addons.mozilla.org/zh-CN/firefox/addon/jotxt-web-clipper/) and choose **Add to Firefox**. For development, clone [`Kaiyuan/jotxt-extension`](https://github.com/Kaiyuan/jotxt-extension) and load `jotxt-extension/` unpacked from `chrome://extensions` / `edge://extensions`, or in Firefox open `about:debugging#/runtime/this-firefox` and load `manifest.json` as a temporary add-on.
3. In the extension settings, enter your JOTXT **Service URL** (e.g. `https://notes.example.com`) and paste the API key. Choose **Save settings**, then **Test connection**.
4. Click the toolbar icon on any page, or right-click a page or selection and choose **Save main content to JOTXT** / **Save selection to JOTXT**. The popup supports **Main content** and **Selection** modes, editable title/text, comma-separated tags, an optional folder, and `Ctrl`/`Cmd` + `Enter` to save. **Convert to note blocks** is on by default; editing the text switches the clip to plain text.

![JOTXT Web Clipper settings](https://kaiyuan.github.io/jotxt/screenshots/usage-extension-options.png)

| Main content | Selection |
| --- | --- |
| <img src="https://kaiyuan.github.io/jotxt/screenshots/usage-extension-popup.png" width="300" alt="JOTXT Web Clipper popup in main content mode"> | <img src="https://kaiyuan.github.io/jotxt/screenshots/usage-extension-selection.png" width="300" alt="JOTXT Web Clipper popup in selection mode"> |

The extension only contacts the Service URL you configure. It has no analytics, remote code, CDN assets, or cookies, and stores its settings locally in `chrome.storage.local`. See the [User Guide](docs/USAGE.md#2-browser-extension-jotxt-web-clipper) for permissions, media limits, and troubleshooting.

### API keys and API applications

Personal API keys are shown once, stored hashed, revocable at any time, and scoped strictly to `/api/extension/v1/*` — they cannot call the rest of the account API. Send a key as `Authorization: Bearer <key>` or `X-API-Key: <key>`. The extension endpoints support CORS preflight so browser and mobile clients can call them directly.

![Settings API tab](https://kaiyuan.github.io/jotxt/screenshots/usage-settings-api.png)

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/api/extension/v1/me` | Validate a key and return the account |
| `GET` | `/api/extension/v1/folders` | List folders for a `folderId` |
| `POST` | `/api/extension/v1/capture` | Create a note from `url`, `title`, `text`, `selection`, `blocks`, `tags`, or `folderId` |
| `POST` | `/api/extension/v1/media` | Upload images/videos (multipart `file`, up to 32 MB) and get a `/media/…` URL |

Example capture with plain text:

```bash
curl -sS -X POST "$JOTXT_URL/api/extension/v1/capture" \
  -H "Authorization: Bearer $JOTXT_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://example.com/article",
    "title": "Article title",
    "text": "First paragraph.\n\nSecond paragraph.",
    "tags": ["reading"],
    "folderId": "fold_optional"
  }'
```

The response is `201 Created` with `{"page":{"id":"pg_…","title":"…"},"url":"…/p/pg_…"}`. Use `blocks` to create headings, lists, quotes, code, images, and video in one request; full field tables, media upload examples, and limits are in the [User Guide](docs/USAGE.md#3-api-keys-and-api-applications).

Common API applications:

- **Shell scripts and cron jobs** — archive links, logs, or digests with `curl`.
- **RSS and newsletter automation** — turn saved articles into structured notes.
- **Desktop launchers** — Raycast, Alfred, Keyboard Maestro, or a Stream Deck button posting a clipboard URL.
- **Internal tools** — browser clients calling the CORS-enabled capture endpoint with a scoped key.
- **Mobile automation** — iOS Shortcuts below, or Android HTTP Shortcuts / Tasker.

Create a separate key per integration and never embed keys in public pages. The full browser API uses the session cookie plus `X-CSRF-Token` instead of personal keys.

### Quick capture on iPhone and iPad (iOS Shortcuts)

Safari on iOS has no desktop extension, so the fastest way to clip a page is the built-in **Shortcuts** app. A Shortcut appears in Safari's Share Sheet, the Shortcuts widget, Control Center, the Action Button, Back Tap, or Siri.

![iOS Shortcuts quick capture flow](https://kaiyuan.github.io/jotxt/screenshots/usage-ios-shortcut.svg)

1. Create an API key named `iOS Shortcut` in **Settings → API**.
2. In Shortcuts, create **Save to JOTXT**, open its details, enable **Show in Share Sheet**, and allow **Safari web pages**, **URLs**, and **Text**.
3. Add actions: **Get URLs from Input** → `URL`; **Get Details of Safari Web Pages** → `Title`; **Get Text from Input** (optional) → article text.
4. Add **Get Contents of URL** with `POST` to `https://notes.example.com/api/extension/v1/capture`, header `X-API-Key` set to your key, and **Request Body: JSON** with fields `url`, `title`, and `text`. Optional fields are `folderId` and `selection` (for selected text); leave `tags` out unless your iOS version supports JSON arrays — JOTXT adds `web-clip` automatically.
5. In Safari, tap **Share → Save to JOTXT**. Open JOTXT to see the note with its tags and `Source:` link.

<img src="https://kaiyuan.github.io/jotxt/screenshots/usage-mobile-clip.png" width="300" alt="Web-clipped note on a phone">

The [User Guide](docs/USAGE.md#4-ios-quick-capture-with-shortcuts) covers selection-only and clipboard variants, folder IDs, Siri/Action Button/Back Tap triggers, and troubleshooting.

### Keyboard shortcuts

| Shortcut | Action |
| --- | --- |
| `⌘K` / `Ctrl+K` | Command palette and search |
| `⌘N` / `Ctrl+N` | New note from a template |
| `⌘J` / `Ctrl+J` | Quick jot overlay |
| `⌘S` / `Ctrl+S` | Save now |
| `⌘Z` / `Ctrl+Z` | Undo |
| `⌘⇧Z` / `Ctrl+Shift+Z` | Redo |
| `Enter` | Split a block at the caret |
| `Backspace` at start | Merge with the previous block |
| `⌘Enter` / `Ctrl+Enter` | Toggle the current to-do; save a clip in the extension popup |
| `Escape` | Close menus and overlays |

Block shortcuts: `#`, `##`, `###`, `-`, `*`, `1.`, `[]`, `[ ]`, `>`, and ` ``` ` at the start of a block followed by space. The `/` menu exposes the same set plus callouts and dividers.

## Architecture

```text
Browser
  Vue 3 ESM (vendored) · CSRF-aware fetch · authenticated UI
        │
        ├── public HTML ── Go html/template · server-rendered public notes
        │
Go binary
  net/http router · sessions · CSRF · rate limiting · admin API
  internal/store (SQLite) · internal/secure (Argon2id/AES-GCM)
  internal/ai (provider adapters) · internal/mail (SMTP)
        │
  data/  jotxt.db + secret.key + files/
```

- `main.go` embeds `web/`, loads or creates the encryption key, opens the store, and starts the server through the launcher.
- `internal/launcher` implements `jotxt.conf`, the five-language first-run terminal/browser wizard, region detection, service commands (`start`/`stop`/`restart`/`status`/`init`/`update`), and PID/log handling.
- `internal/platform` contains OS integration: documents/desktop folders, terminal detection, detached processes, browser launching, desktop shortcuts, and the Windows tray icon/menu.
- `internal/updater` checks GitHub Releases, compares semantic versions, and downloads release binaries through the mirror or directly.
- `internal/store` owns the SQLite schema, migrations, users, sessions, API keys, invites, audit log, scoped pages, public pages, AI usage, and backups.
- `internal/secure` provides Argon2id password hashing, hashed session/API tokens, AES-256-GCM secret encryption, validation, and slug generation.
- `internal/httpapi` owns routing, authentication middleware, CSRF, security headers, rate limiting, admin endpoints, public rendering, and extension capture.
- `internal/ai` implements OpenAI-compatible, Anthropic, and Gemini adapters with provider presets and SSRF-aware HTTP dialing.
- `internal/mail` sends invitations and test messages over SMTP (STARTTLS, implicit TLS, or plain).
- `web/js` is plain ESM: `auth.js` for login/setup, `main.js`/`App.js` for the authenticated app, `store.js` for reactive state, and `components/` for views.
- `../jotxt-extension/` is a standalone MV3 extension with no build step, kept as a sibling of this main project.

### Project layout

```
main.go                     server entry point, launcher hook, embedded assets
internal/launcher/          config, setup wizard, service commands, updates
internal/platform/          OS integration: detach, browser, shortcut, tray
internal/updater/           GitHub release check, semver compare, download
internal/store/             schema, users, pages, settings, public data, AI usage
internal/httpapi/           auth, admin, pages, public HTML, AI, uploads, extension
internal/htmlsanitize/      safe inline-styled web-clip fragments
internal/secure/            password hashing, token hashing, AES-GCM, validation
internal/ai/                provider presets and chat adapters
internal/mail/              SMTP delivery
internal/ratelimit/         token buckets and login lockout
web/auth.html               first-run, sign-in, and invitation registration
web/public.html             server-rendered public profile and note template
web/index.html              authenticated SPA shell
web/js/                     Vue app, components, i18n, API client
web/css/                    tokens, shell, editor, overlays, auth, public, admin
../jotxt-extension/         Chrome/Edge web clipper (sibling of this folder)
scripts/install.sh          Linux/macOS one-key installer
scripts/install.ps1         Windows one-key installer (PowerShell 5.1+)
Dockerfile, docker-compose.yml, Makefile
docs/USAGE.md               user guide in Markdown (English)
docs/USAGE.zh-CN.md         user guide in Markdown (Simplified Chinese)
docs/usage.html             GitHub Pages usage guide (5 languages, screenshots)
docs/UI-DESIGN.md           design system and asset inventory
docs/DEPLOYMENT.md          deployment, TLS, backups, multi-arch
docs/ui-preview.html        static preview, including the multilingual section
```

## API

All JSON responses use camelCase fields. Authenticated browser requests use the session cookie plus `X-CSRF-Token`; extension requests use `Authorization: Bearer <api-key>`.

### Authentication

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/api/auth/status` | Setup state, session state, public site flags |
| `POST` | `/api/setup` | Create the first administrator (only when no admin exists) |
| `POST` | `/api/auth/login` | Sign in |
| `POST` | `/api/auth/register` | Register with an invitation or open registration |
| `POST` | `/api/auth/logout` | End the session |
| `GET` | `/api/me` | Current user, AI usage, and interface preferences |
| `PATCH` | `/api/me` | Update email |
| `POST` | `/api/me/password` | Change password and rotate the session |
| `GET/PUT` | `/api/me/preferences` | Read or replace the account-wide interface preferences |
| `GET` | `/api/me/stats` | Per-note word, block, character, tag, folder, and trash totals |
| `GET` | `/api/me/files` | List stored files with their note references and unused status |
| `POST` | `/api/me/files/cleanup` | Permanently delete files not referenced by any note |
| `GET/POST` | `/api/me/api-keys` | List or create API keys |
| `DELETE` | `/api/me/api-keys/{id}` | Revoke an API key |
| `GET/PUT` | `/api/me/ai` | Read or save the user's AI configuration |
| `POST` | `/api/me/ai/test` | Test the configured provider |
| `POST` | `/api/ai/chat` | Run an AI chat completion |
| `POST` | `/api/uploads` | Upload a JPEG/PNG/WebP/GIF image |
| `POST` | `/api/attachments` | Upload a local attachment (image, video, audio, PDF, text, or other file; up to 32 MB) |

### Pages

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/api/bootstrap` | User, preferences, site flags, pages, templates, trash, metadata |
| `GET` | `/api/pages?trashed=1&templates=1` | List the user's pages, trash, or visible templates |
| `GET/POST` | `/api/folders` | List or create folders |
| `PATCH/DELETE` | `/api/folders/{id}` | Rename or delete a folder (pages move to Unfiled) |
| `POST` | `/api/pages` | Create a page or copy a template; `title` overrides the template title |
| `GET` | `/api/pages/{id}` | Page with ordered blocks |
| `PATCH` | `/api/pages/{id}` | Update title, icon, cover, tags, pin, trash, public state |
| `DELETE` | `/api/pages/{id}` | Move to Trash |
| `POST` | `/api/pages/{id}/restore` | Restore from Trash |
| `DELETE` | `/api/pages/{id}/permanent` | Delete permanently; `?files=1` also removes files used only by that note |
| `POST` | `/api/pages/{id}/duplicate` | Copy a page and its blocks |
| `PUT` | `/api/pages/{id}/blocks` | Replace the block list |
| `POST` | `/api/pages/{id}/blocks` | Append a block |
| `GET` | `/api/pages/{id}/export` | Download Markdown |
| `GET` | `/api/me/export` | Download every owned note as a portable ZIP archive |
| `POST` | `/api/me/import` | Import a ZIP archive or Markdown document into the account |
| `GET` | `/api/templates` | List built-in and private user templates |
| `POST` | `/api/templates/import` | Import an exported template document |
| `GET` | `/api/templates/{id}/export` | Download a portable template document |
| `DELETE` | `/api/templates/{id}` | Delete a template owned by the user |
| `GET` | `/api/search?q=…` | Search the user's titles and blocks |

### Public, admin, and extension

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/api/events` | Server-Sent Events stream for live cross-device refresh |
| `GET` | `/api/public/{username}` | Public profile data; optional `folder` or `tag` filter |
| `GET` | `/api/public/{username}/{slug}` | Public page data |
| `GET` | `/u/{username}` | Public profile HTML |
| `GET` | `/u/{username}/{slug}` | Public note HTML |
| `GET` | `/api/admin/overview` | Counts and recent audit entries |
| `GET/POST` | `/api/admin/users` | List or create users |
| `PATCH` | `/api/admin/users/{id}` | Role, status, AI quota |
| `POST` | `/api/admin/users/{id}/password` | Reset a password |
| `DELETE` | `/api/admin/users/{id}` | Delete a user and their data |
| `GET/POST` | `/api/admin/invites` | List or create invitations |
| `DELETE` | `/api/admin/invites/{id}` | Revoke an invitation |
| `GET/PUT` | `/api/admin/settings` | Site, access, SMTP, and AI defaults |
| `POST` | `/api/admin/settings/test-email` | Send a test email |
| `GET` | `/api/admin/backup` | Download a SQLite snapshot |
| `POST` | `/api/admin/purge-trash` | Permanently clear Trash |
| `GET` | `/api/admin/pages` | Search all pages |
| `DELETE` | `/api/admin/pages/{id}` | Delete any page |
| `GET` | `/api/admin/audit` | Audit log |
| `GET` | `/api/admin/plugins` | List discovered plugins with validation errors |
| `PATCH` | `/api/admin/plugins/{id}` | Enable or disable a plugin |
| `GET` | `/api/plugins` | List enabled plugins for the browser loader |
| `GET` | `/plugins/{id}/{path}` | Serve a file from an enabled plugin folder |
| `GET` | `/api/extension/v1/me` | Validate an API key |
| `GET` | `/api/extension/v1/folders` | List folders for the clipper |
| `POST` | `/api/extension/v1/capture` | Save a page or selection from the extension |
| `POST` | `/api/extension/v1/media` | Store an image or video downloaded by the extension |
| `GET` | `/api/health` | Liveness check |

## Security notes

- Passwords use Argon2id with a 64 MB memory cost; password changes invalidate all sessions.
- Session tokens are random, stored hashed, sent in HttpOnly/SameSite=Lax cookies, and rotated on login and password change.
- State-changing browser requests require a double-submit CSRF token and same-origin `Origin`.
- API keys are random, stored hashed, shown once, revocable, and limited to the extension API.
- Web-clip HTML is sanitized on storage and again when a public page is rendered. Scripts, event handlers, forms, iframes, SVG, unsafe URLs, fixed positioning, and URL-loading CSS are removed. Styles are kept inline, so clips do not inject global CSS into JOTXT.
- Clipped pages may reference remote images when a file cannot be downloaded. The image host can see requests when the note is viewed; `img-src` allows those images and adds `referrerpolicy="no-referrer"` to image tags.
- Extension media is content-sniffed and limited to common image and video types; files are written under the signed-in user's folder in `data/files`. Image and video block sources are validated on storage, and unsafe URLs degrade to a text block.
- Local attachments are stored under randomized filenames in `data/files/<userID>/`. `/media/` only serves an allowlist of image, video, audio, PDF, and plain-text types inline with `X-Content-Type-Options: nosniff`; HTML, SVG, scripts, and unknown files are always forced to download as `application/octet-stream` attachments.
- Login attempts are rate-limited per IP and locked with exponential backoff per account; general APIs and extension capture have separate limits.
- SMTP passwords and AI API keys are encrypted with AES-256-GCM using `data/secret.key` or `JOTXT_SECRET`.
- Public pages escape all note content; public HTML is server-rendered with `html/template`.
- AI provider URLs default to public addresses only. Private/loopback targets require the administrator to enable private AI endpoints, which widens SSRF exposure.
- Security headers include CSP, `X-Content-Type-Options`, `Referrer-Policy`, frame protection, and HSTS when served over TLS.
- Plugins are browser code served from the origin of the JOTXT instance. They run with the signed-in user's permissions and can call the same API, so only install plugins you trust. Go code is never loaded from the data folder; the server only discovers manifests and serves static files. Disabled plugins are hidden from the loader and their assets return 404.
- Template imports are limited to known block types and size limits; Web Clip markup is sanitized on import, and only the owner of a template can export or delete it. Built-in templates are read-only.
- Account archives are limited to 64 MB and a bounded number of notes, blocks, and uncompressed bytes. ZIP entry paths are normalised and traversal is rejected, attachments are content-sniffed against the media allowlist, and imported notes, folders, and media are always written under the signed-in user.
- Serve over HTTPS for any non-local deployment. Run behind a reverse proxy and set `JOTXT_TRUST_PROXY=true` only when the proxy is the sole entry point.
- Back up `data/` regularly and keep `secret.key` private.

## Versioning

- **Application default:** `internal/version/version.go` (`0.0.6`). The API returns it in `/api/health`, `/api/me`, and bootstrap metadata; the UI displays `meta.version`.
- **Release override:** the GitHub Actions release workflow builds with `-ldflags "-X jotxt/internal/version.Version=<tag without v>"`, and the Docker build receives the same value through `--build-arg VERSION=...`.
- **Extension version:** `../jotxt-extension/manifest.json`. The popup and options pages read `chrome.runtime.getManifest().version` at runtime.
- **Documentation preview:** `docs/ui-preview.html` carries its own display version text and is documentation only.

For future releases, update the default application version file and the extension manifest when needed, then push a `vX.Y.Z` tag. Release artifacts and Docker images take their version from the tag without editing more files.

## Development

- Frontend changes require rebuilding the Go binary because `web/` is embedded.
- `GOTOOLCHAIN=local go build .` builds the root package. Avoid `go build ./...` in this checkout because the optional local `gomodcache/` folder contains vendored Go sources.
- `GOTOOLCHAIN=local go test . ./internal/...` runs the test suite.
- `make cross` builds Linux/macOS/Windows amd64/arm64 binaries into `dist/`; Windows builds use `-H=windowsgui`.
- `make docker-build` builds the local image; use `docker buildx` for multi-arch releases.
- The server logs requests and startup details to stdout.

## Design

The visual language, tokens, component rules, responsive behaviour, and asset inventory are documented in [`docs/UI-DESIGN.md`](docs/UI-DESIGN.md). Open [`docs/ui-preview.html`](docs/ui-preview.html) for a hands-on inventory, including the multilingual showcase. The preview is a design reference and is not embedded in the binary.

## Extending JOTXT

- **[User guide](https://kaiyuan.github.io/jotxt/usage.html)** — workspace tour, browser extension, API applications, and iOS Shortcuts quick capture, with screenshots, localized in five languages. Markdown copies: [English](docs/USAGE.md) · [简体中文](docs/USAGE.zh-CN.md).
- **[Plugins](docs/PLUGINS.md)** — add commands, top-bar controls, event listeners, and API-backed actions with a folder under `data/plugins/<id>/`. The server only reads `plugin.json` and serves static files; plugin modules run in the browser with the signed-in user's session.
- **[Templates](docs/TEMPLATES.md)** — create private templates from any page or the gallery, then export and import portable `.jotxt-template.json` documents between JOTXT installations.

## Project site

The GitHub Pages site lives in [`docs/index.html`](docs/index.html) with an illustrated, five-language user guide at [`docs/usage.html`](docs/usage.html). It uses a self-contained copy of the design tokens, fonts, brand assets, and screenshots so it works under `https://kaiyuan.github.io/jotxt/`. The workflow [`.github/workflows/pages.yml`](.github/workflows/pages.yml) publishes the `docs/` folder. When the design tokens or preview assets change, refresh `docs/assets/` from `web/` so the site and interface preview stay in sync.

Both the landing page and the usage guide are localized through [`docs/assets/site-i18n.js`](docs/assets/site-i18n.js), covering the same five locales as the app: English, Simplified Chinese, Traditional Chinese, Japanese, and Korean. Visitors can switch languages from the top bar; the choice is remembered in `localStorage`, the first visit follows the browser language, and `?lang=zh-CN` (or `zh-TW`, `ja`, `ko`) deep-links to a locale.

To enable it, open **Settings → Pages → Build and deployment** and set **Source** to **GitHub Actions**, then push to `main` or run the workflow manually.

## License

JOTXT is free software licensed under the **GNU General Public License, version 3 or later** (GPL-3.0-or-later). You may redistribute and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.

See [`LICENSE`](LICENSE) for the complete license text and [`NOTICE`](NOTICE) for the copyright notice. Third-party dependencies, fonts, and other bundled assets remain under their respective licenses. The browser extension in [`Kaiyuan/jotxt-extension`](https://github.com/Kaiyuan/jotxt-extension) is released under the same terms.

## Browser support

JOTXT targets modern evergreen browsers with ES modules, import maps, `contenteditable`, and CSS custom properties. The app works down to 390px; the sidebar becomes a drawer below 960px.
