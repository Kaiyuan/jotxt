# JOTXT User Guide

**Online version (5 languages):** <https://kaiyuan.github.io/jotxt/usage.html>

**English** · [简体中文](USAGE.zh-CN.md)

This guide walks through everyday use of JOTXT: writing and organizing notes,
clipping pages with the browser extension, calling the API from your own tools,
and capturing web pages from an iPhone or iPad with a one-tap Shortcut.

![JOTXT workspace home](screenshots/usage-workspace.png)

## Contents

- [1. Workspace basics](#1-workspace-basics)
- [2. Browser extension (JOTXT Web Clipper)](#2-browser-extension-jotxt-web-clipper)
- [3. API keys and API applications](#3-api-keys-and-api-applications)
- [4. iOS quick capture with Shortcuts](#4-ios-quick-capture-with-shortcuts)
- [5. Keyboard shortcuts](#5-keyboard-shortcuts)
- [6. Security, backups, and more docs](#6-security-backups-and-more-docs)

## 1. Workspace basics

### First run and accounts

- Open your JOTXT address (for example `http://localhost:58680` or
  `https://notes.example.com`). On a fresh installation the first visitor creates
  the administrator account.
- If an administrator has enabled registration or sent an invitation, other
  people sign in or register from the same sign-in screen.
- Your theme, palette, language, page width, text size, editing mode, reduced
  motion, and sidebar state are saved to your account under **Settings**, so
  other devices pick them up automatically.

### Writing notes

Press **New page** (or `⌘N` / `Ctrl+N`) to pick a template or start blank. Write
with the block editor: text, headings, to-dos, bulleted and numbered lists,
quotes, callouts, code, dividers, images, video, web clips, and tables.

- Use the formatting bar above the blocks to change the current block style
  (text, headings, lists, to-do, quote, callout, code, table, divider) and to
  apply bold, italic, strikethrough, inline code, or a link to the selection.
- Type `/` for the slash menu, or use Markdown shortcuts such as `# `, `## `,
  `- `, `1. `, `[] `, `> `, and ```` ``` ```` at the start of a block.
- Inline Markdown works while typing: `**bold**`, `*italic*`, `~~strike~~`,
  `` `code` ``, and `[links](https://example.com)`.
- Switch between **Rich text** and **Plain text** from the format bar or
  **Settings → Appearance**. Plain-text mode shows and edits raw Markdown
  source without inline rendering or automatic conversion; toolbar and
  shortcut formatting insert Markdown markers instead. The mode is saved to
  your account.
- Code blocks have an **editable language picker**. Choose a preset or type any
  custom language name; presets get live syntax highlighting, and unknown names
  are preserved and rendered as plain text.
- Drag the handle on the left of a block to reorder blocks. Select across
  multiple blocks to copy, cut, delete, or replace text.
- Paste a Markdown document or a full HTML article and JOTXT splits it into
  native headings, paragraphs, lists, quotes, code, tables, and media blocks.

![JOTXT editor with tags, cover, code block, and tasks](screenshots/usage-editor.png)

### Tags, folders, search, and Trash

- Add tags from the note header or with `#tag` in the tag field. Tags across all
  notes are available as filters on Home and in public profiles.
- Folders live in the sidebar. Create one with the folder button, rename or
  delete it from its menu, and drag notes onto a folder to file them. A single
  click expands or collapses a folder; a double click opens the folder view.
- Search from the top of the sidebar or press `⌘K` / `Ctrl+K` to open the command
  palette. It searches note titles and block text.
- Moving a note to Trash keeps its files. Restore it from **Trash**, or empty
  Trash to delete permanently. Purging Trash cleans up files no remaining note
  references.

### Files and attachments

The **Files** item in the sidebar is the account storage manager. Switch between
thumbnail **Grid** and **List** views; the choice is remembered in the browser.
Each file shows whether any note uses it, and files used by no note are marked
**Unused** and can be deleted in one confirmed action.

- Choose **Insert file** in the editor toolbar to pick a file already stored on
  the account, or upload files from your computer (choose several or drop them
  onto the upload area, up to 32 MB each). Images and videos become media blocks;
  other files become Markdown links.
- The **Attachments** section at the bottom of each note lists the files it
  references. Click a card to open a quick preview for images, video, audio,
  PDFs, and text files; HTML, SVG, and other active or binary files offer a
  download instead of running in the page.
- Permanently deleting a note can also delete files used only by that note.
  Shared files are always kept.
- Moving a note to Trash does not delete its files.

![Files view with grid thumbnails and unused badge](screenshots/usage-files.png)

### Statistics

The **Statistics** page gives a quiet overview of the workspace: pages, words,
blocks, writing streak, a words chart, tag distribution, a month calendar with a
daily agenda, and a sixteen-week activity heatmap. Click a calendar day to see
the notes updated that day and open one directly.

![Statistics page with metrics, charts, calendar, and heatmap](screenshots/usage-stats.png)

### Public notes, templates, AI, and import/export

- **Public notes:** open the page menu (⋯) and choose **Make public**. The note
  is published at `/u/{username}/{slug}` and listed on your public profile at
  `/u/{username}`. Public pages follow the visitor's light/dark preference and
  offer five interface languages.
- **Templates:** browse built-in and private templates under **Templates**. Turn
  any page into a template from the page menu, or export and import templates as
  portable JSON files.
- **AI:** open **Settings → AI**, choose a provider preset or any
  OpenAI-compatible endpoint, add a key, and save. Use **AI assist** in the editor
  to summarize, improve, or continue a note.
- **Export and import:** **Settings → Account** exports every note as a ZIP of
  Markdown files plus an `attachments/` folder and a `jotxt.notes` manifest that
  restores blocks, covers, folders, tags, and icons on another JOTXT server.
  Imports also accept ZIPs of Markdown files and single Markdown documents.
- **Install as an app:** JOTXT is an installable PWA. On iOS or Android, use the
  browser's **Add to Home Screen** action for a standalone app experience;
  dark mode uses a true-black OLED palette on mobile.

## 2. Browser extension (JOTXT Web Clipper)

The JOTXT Web Clipper is a Manifest V3 extension for Chrome, Edge (also
compatible with Chromium browsers), and Firefox that saves the page you are
reading, or just a selected passage, into your JOTXT workspace as native note blocks.

### Install

The recommended way is your browser's add-on store:

1. Chrome/Edge: open [JOTXT Web Clipper on the Chrome Web Store](https://chromewebstore.google.com/detail/jotxt-web-clipper/fjhfodkpakmldpbccfeilnophklciifa)
   and choose **Add to Chrome** (Edge also supports Chrome extensions).
2. Firefox: open [JOTXT Web Clipper on Firefox Add-ons](https://addons.mozilla.org/zh-CN/firefox/addon/jotxt-web-clipper/)
   and choose **Add to Firefox**.
3. Pin **JOTXT Web Clipper** to the toolbar.

For development installs (optional):

1. Clone or download
   [`Kaiyuan/jotxt-extension`](https://github.com/Kaiyuan/jotxt-extension).
2. Chrome/Edge: open `chrome://extensions` (or `edge://extensions`), turn on
   **Developer mode**, and choose **Load unpacked** for the `jotxt-extension/`
   folder.
3. Firefox: open `about:debugging#/runtime/this-firefox`, choose
   **Load Temporary Add-on**, and select `manifest.json` in the
   `jotxt-extension/` folder. Temporary add-ons stay until Firefox restarts;
   run `tools/sign-extension.sh --zip-only` to build
   `dist/jotxt-extension-0.0.4-firefox.zip` for Firefox Add-ons signing.

### Create an API key in JOTXT

1. Open JOTXT and go to **Settings → API**.
2. Name the key (for example `web-clipper`), choose **Generate key**, and copy it
   immediately — the full key is shown only once.
3. Create a separate key for each device or purpose so a lost device can be
   revoked without affecting the others.

![Settings API tab with generated key list](screenshots/usage-settings-api.png)

### Configure the extension

Open the extension's settings page (the gear in the popup, or *Details →
Extension options*).

![JOTXT Web Clipper settings page](screenshots/usage-extension-options.png)

| Field | Value |
| --- | --- |
| **Service URL** | Base URL of your JOTXT server, e.g. `https://notes.example.com` or `http://localhost:58680`. A trailing slash is removed automatically. |
| **Username (optional)** | A local display label only; it is never sent to the server. |
| **API key** | The key from **Settings → API**. It is sent as `Authorization: Bearer <key>`. |
| **Color palette** | Warm (paper and sand), Cool (slate and mist), or Gray (graphite and ash). Applies to the popup and settings pages and follows the browser's light/dark mode. |
| **Language** | English, Simplified Chinese, Traditional Chinese, Japanese, or Korean. Stored locally. |

Choose **Save settings**, then **Test connection**. This calls
`GET /api/extension/v1/me` and should confirm the key is valid.

### Clip a page

Click the toolbar icon to open the popup. The title is prefilled from the tab
and the editor is prefilled with the page's main content (capped at 20,000
characters).

| Main content mode | Selection mode |
| --- | --- |
| <img src="screenshots/usage-extension-popup.png" width="330" alt="Extension popup in main content mode"> | <img src="screenshots/usage-extension-selection.png" width="330" alt="Extension popup in selection mode"> |

1. Switch between **Main content** and **Selection** with the segmented control at
   the top of the content field. Selection mode is disabled when nothing is
   selected on the page.
2. Keep **Convert to note blocks** on (default) to turn headings, paragraphs,
   lists, quotes, code, dividers, tables, images, and video into editable JOTXT
   blocks. The extension downloads accessible images, video files, and posters
   and uploads them to your JOTXT data folder so clips keep working after the
   source page changes. Media that cannot be fetched (hotlink protection or over
   24 MB) stays as a link.
3. Edit the title, text, or comma-separated **Tags** (default `web-clip`) if
   needed. Editing the text switches conversion off and saves plain text instead.
4. Optionally choose a **Folder**. The last selected folder is remembered.
5. Choose **Save to JOTXT**, or press `Ctrl`/`Cmd` + `Enter`. A success message
   appears in the popup and the note is created with a `Source:` link.

You can also right-click a page or a selected passage and choose **Save main
content to JOTXT** or **Save selection to JOTXT**. The background worker runs the
same extraction and shows a desktop notification when it finishes.

### Privacy and permissions

The extension only contacts the Service URL you configure, has no analytics,
remote code, CDN assets, or cookies, and stores its settings locally in
`chrome.storage.local`. The API key lives in your browser profile — treat that
profile as sensitive and revoke keys you no longer use. The extension requests
access to pages so it can read the active tab and download media from the page
you explicitly clip. It never sends clips anywhere except your JOTXT server.

### Extension troubleshooting

- **“Could not read this page”** — browser-internal pages (`chrome://`, the Web
  Store, other extensions) cannot be scripted. Use a regular `http(s)` page.
- **Connection failed / HTTP 401** — recheck the API key and Service URL, then
  use **Test connection**.
- **Network error** — confirm the server is running and reachable from the
  browser; if a reverse proxy sits in front, forward the `Authorization` header
  and do not strip the CORS headers.
- **Nothing is clipped from a JavaScript app** — give the page a moment to load,
  or select the text manually and use **Selection**.
- **The whole page is missing and only the source link arrived** — the extractor
  could not read the main content. Select the text and use Selection mode.

## 3. API keys and API applications

Personal API keys are for automation and capture clients. They are shown once,
stored hashed on the server, can be revoked at any time, and are scoped strictly
to `/api/extension/v1/*` — they cannot call the rest of the account API (pages,
settings, admin). The rest of the browser API uses the signed-in session cookie
plus `X-CSRF-Token`.

### Authentication

Send the key with either header:

```bash
# Preferred (same header the browser extension uses)
Authorization: Bearer jotxt_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx

# Also accepted (convenient for Shortcuts and simple scripts)
X-API-Key: jotxt_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
```

Set a shell variable for the examples below:

```bash
export JOTXT_URL="https://notes.example.com"
export JOTXT_KEY="jotxt_your_key_here"
```

### Endpoints

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/api/extension/v1/me` | Validate a key and return the account username/email |
| `GET` | `/api/extension/v1/folders` | List folders so a client can choose a `folderId` |
| `POST` | `/api/extension/v1/capture` | Create a note from a page, selection, plain text, or structured blocks |
| `POST` | `/api/extension/v1/media` | Upload an image or video (multipart field `file`) and get a `/media/…` URL |

`OPTIONS` preflight and permissive CORS are enabled for `/api/extension/*`, so
browser-based clients can call these endpoints with an API key. All requests
should use HTTPS outside local development.

### Verify a key

```bash
curl -sS "$JOTXT_URL/api/extension/v1/me" \
  -H "Authorization: Bearer $JOTXT_KEY"
```

```json
{"user":{"username":"alice","email":"alice@example.com"}}
```

### List folders

```bash
curl -sS "$JOTXT_URL/api/extension/v1/folders" \
  -H "X-API-Key: $JOTXT_KEY"
```

```json
{
  "folders": [
    {
      "id": "fold_abc123",
      "ownerId": "usr_abc123",
      "name": "Work",
      "position": 1,
      "pageCount": 3,
      "createdAt": "2026-12-14T10:00:00Z",
      "updatedAt": "2026-12-14T10:00:00Z"
    }
  ]
}
```

### Capture a page

At minimum, send a `url` and/or `title` and some text. The server creates a note
with the 🔖 icon, adds `web-clip` to its tags, and appends a `Source: <url>`
block. `text` is split into paragraph blocks; `selection` takes priority over
`text` and becomes a quote block.

```bash
curl -sS -X POST "$JOTXT_URL/api/extension/v1/capture" \
  -H "Authorization: Bearer $JOTXT_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://example.com/essays/quiet-notes",
    "title": "The quiet craft of taking notes",
    "text": "The quiet craft of taking notes is a practice, not a performance.\n\nAttention is a practice, not a personality trait.",
    "tags": ["reading", "web-clip"],
    "folderId": "fold_abc123"
  }'
```

A successful capture returns `201 Created`:

```json
{
  "page": {
    "id": "pg_abc123",
    "title": "The quiet craft of taking notes",
    "publicSlug": ""
  },
  "url": "https://notes.example.com/p/pg_abc123"
}
```

Accepted fields:

| Field | Type | Notes |
| --- | --- | --- |
| `url` | string | Must be an `http(s)` URL. Used for the source link and default title. |
| `title` | string | Up to 200 characters. Defaults to the URL host or “Web clip”. |
| `text` | string | Plain text content, up to 50,000 characters. |
| `selection` | string | Selected passage; stored as a quote block when present. |
| `html` | string | Legacy sanitized web-clip markup, used only when `blocks` is empty. |
| `blocks` | array | Native blocks (see below). Up to 400 blocks, 8,000 characters each. |
| `tags` | string array | Up to 20 tags, 30 characters each. `web-clip` is always added. |
| `folderId` | string | Optional folder from `/api/extension/v1/folders`. Unknown folders fall back to Unfiled. |
| `mode` | string | `page` or `selection` (used with `html`). |
| `background`, `color` | string | Optional styling for legacy HTML web clips. |

Allowed block types are `text`, `heading1`, `heading2`, `heading3`, `bullet`,
`numbered`, `todo`, `quote`, `callout`, `code`, `divider`, `webclip`, `image`,
`video`, and `table`. Image and video blocks need a `props.src`.

### Capture structured blocks

Use `blocks` to create a rich note in one request. `props` can carry a code
language, callout title, or media details:

```bash
curl -sS -X POST "$JOTXT_URL/api/extension/v1/capture" \
  -H "X-API-Key: $JOTXT_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://example.com/guide",
    "title": "Release checklist",
    "tags": ["work"],
    "blocks": [
      {"type": "heading2", "text": "Before shipping"},
      {"type": "bullet", "text": "Run the test suite"},
      {"type": "todo", "text": "Post the changelog", "checked": false},
      {"type": "code", "text": "go test ./...", "props": {"language": "bash"}},
      {"type": "quote", "text": "A good release is quiet."}
    ]
  }'
```

### Upload media for a clip

Upload images or common videos (up to 32 MB) first, then reference the returned
`/media/…` path in image or video blocks:

```bash
curl -sS -X POST "$JOTXT_URL/api/extension/v1/media" \
  -H "Authorization: Bearer $JOTXT_KEY" \
  -F "file=@cover.png"
```

```json
{
  "url": "/media/usr_abc123/abc123def456.png",
  "name": "abc123def456.png",
  "size": 48213,
  "contentType": "image/png"
}
```

Then include a block such as:

```json
{"type": "image", "text": "Diagram caption", "props": {"src": "/media/usr_abc123/abc123def456.png"}}
```

### Limits and errors

- JSON request bodies are limited to 8 MB; media uploads to 32 MB.
- Capture traffic has its own rate limit. A `429` response includes `Retry-After`;
  wait and retry rather than sending a burst.
- Errors use JSON: `{"error":"..."}`. Common statuses: `400` invalid JSON,
  oversized body, or non-http(s) URL; `401` missing/invalid key; `403` key used
  outside the extension API; `405` wrong method; `415` unsupported media type;
  `429` rate limited.
- A key that is revoked returns `401` immediately.

### Ideas for API applications

Because capture is a single authenticated `POST`, almost anything can save into
JOTXT:

- **Shell scripts and cron jobs** — archive links, logs, or daily digests with `curl`.
- **RSS/newsletter automation** — turn saved articles into notes with a small
  script, using `blocks` for structure.
- **Desktop launchers** — Raycast, Alfred, Keyboard Maestro, or a Stream Deck
  button can call the same endpoint with a URL from the clipboard.
- **Mobile automation** — iOS Shortcuts (below), Android HTTP Shortcuts/Tasker.
- **Internal tools** — browser clients can call the CORS-enabled extension API
  with a scoped key; keep keys server-side or on the user's own device.

Do not embed an API key in a public web page. Create a key per integration and
revoke it from **Settings → API** when it is no longer needed.

## 4. iOS quick capture with Shortcuts

Safari on iPhone and iPad does not support desktop Chrome extensions, so the
fastest way to clip a web page into JOTXT is the built-in **Shortcuts** app. A
Shortcut appears in Safari's Share Sheet, the Shortcuts widget, Control Center
(iOS 18+), the Action Button (supported iPhone models), Back Tap, or Siri.

![iOS Shortcuts flow: Share Sheet → Shortcut → JOTXT note](screenshots/usage-ios-shortcut.svg)

### Before you start

1. Your JOTXT server must be reachable from the iPhone/iPad. Use an HTTPS URL
   (for example `https://notes.example.com`) or a VPN such as Tailscale.
2. Create an API key in **Settings → API** and name it `iOS Shortcut`.
3. Optionally note the folder ID you want clips to land in by calling
   `/api/extension/v1/folders` or leaving it blank for Unfiled.

### Build the “Save to JOTXT” Shortcut

1. Open **Shortcuts** and tap **+** to create a new shortcut. Name it
   **Save to JOTXT**.
2. Tap the info button (ⓘ) or **Details**, enable **Show in Share Sheet**, and
   allow the input types **Safari web pages**, **URLs**, and **Text**. Choose
   **Done**.
3. Add these actions in order. In Shortcuts, tap a parameter to insert the
   previous action's result as a variable:
   1. **Get URLs from Input** — input: *Shortcut Input*. This becomes `URL`.
   2. **Get Details of Safari Web Pages** — input: *Shortcut Input*, detail:
      **Title**. This becomes `Title`. If Safari did not pass a web page, you can
      skip this field; JOTXT falls back to the URL host.
   3. **Get Text from Input** — input: *Shortcut Input* (or, if available on your
      iOS version, add **Get Article from Input** first and pass its result to
      **Get Text from Input**). This becomes `Article text` and is optional.
   4. **Get Contents of URL** — configure it as follows:
      - **URL:** `https://notes.example.com/api/extension/v1/capture`
      - Tap **Show More**, set **Method** to `POST`.
      - **Headers:** add `X-API-Key` with your key. You can also add
        `Content-Type: application/json`.
      - **Request Body:** choose `JSON`, then add these fields:

        | Key | Value | Required |
        | --- | --- | --- |
        | `url` | The `URL` variable | Recommended |
        | `title` | The `Title` variable | Optional |
        | `text` | The `Article text` variable | Optional |
        | `selection` | Selected text, if you build a Selection shortcut | Optional |
        | `folderId` | Folder ID such as `fold_abc123` | Optional |

        Leave `tags` out unless your iOS version lets you create a JSON array
        value; JOTXT adds the `web-clip` tag automatically.
   5. Optional confirmation: add **Get Dictionary from Input** using the result
      of **Get Contents of URL**, then **Get Value for Key** with key `url`, then
      **Show Notification** or **Show Result** to see the new note link.
4. Choose **Done** to save the shortcut. You can also add it to the Home Screen
   (Share Sheet / Shortcuts details) or assign it to Back Tap under
   **Settings → Accessibility → Touch → Back Tap**.

### Use it from Safari

1. Open any article in Safari.
2. Tap **Share**, then **Save to JOTXT**. On first use, allow the shortcut to
   connect to your server.
3. Open JOTXT (or the installed PWA) — the new note appears at the top with the
   `web-clip` tag and a `Source:` link. The note on a phone looks like this:

<img src="screenshots/usage-mobile-clip.png" width="320" alt="Web-clipped note on a phone with source link and tags">

### Capture just a selection

Create a second shortcut named **Save selection to JOTXT** with the same
**Get Contents of URL** action, but:

- Enable only **Text** (and optionally **Safari web pages** / **URLs**) in its
  Share Sheet settings.
- Send the selected text in the `selection` field instead of `text`. JOTXT stores
  it as a quote block (and still appends the source URL when `url` is present).
- If the Share Sheet does not include the page URL with a text selection, either
  omit `url` or add **Get URLs from Input** when available; the clip still saves.

### Use it without opening Safari

- **Clipboard:** create a variant that takes no Share Sheet input, add **Get
  Clipboard**, pass that to **Get URLs from Input**, and send `url`. Run it from
  the Home Screen, Back Tap, the Action Button, or **Hey Siri, save to JOTXT**.
- **Siri:** name the shortcut clearly, then say “Hey Siri, Save to JOTXT” and
  share the page into it, or run the clipboard variant.
- **Home Screen / Control Center:** add the Shortcut as a Home Screen icon or
  Control Center control for one-tap capture from any app that copies a URL.

### iOS Shortcut troubleshooting

| Symptom | Fix |
| --- | --- |
| `401` / “Invalid API key” | Recheck the `X-API-Key` header value in **Get Contents of URL** and regenerate the key if it was revoked. |
| `400` `url must be an http(s) URL` | Pass the actual URL (from **Get URLs from Input**), not the whole Safari web page object. |
| “Could not connect to the server” | Confirm the server is reachable from cellular/Wi-Fi and uses HTTPS with a valid certificate. Try the URL in Safari on the same device. |
| The shortcut asks for permission every time | Open the shortcut details and ensure the server URL is always allowed; re-run once to accept the network prompt. |
| `429` or “Too many requests” | Capture traffic is rate-limited. Wait for the Retry-After period before trying again. |
| Note saved with only the title and source link | The text extraction action returned nothing. Add **Get Text from Input** / **Get Article from Input** or paste the text manually later. |
| Wrong folder or tag | Check `folderId` with `/api/extension/v1/folders`; custom tags must be a JSON array, otherwise leave them out and retag in JOTXT. |

## 5. Keyboard shortcuts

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
| `⌘Enter` / `Ctrl+Enter` | Toggle the current to-do; in the extension popup, save the clip |
| `Escape` | Close menus and overlays |

## 6. Security, backups, and more docs

- Serve JOTXT over HTTPS outside local development. API keys are bearer
  credentials: store them in a password manager or device keychain, use a
  separate key per device, and revoke unused keys in **Settings → API**.
- Back up the `data/` folder regularly (`jotxt.db`, `secret.key`, uploaded files,
  and plugins). Administrators can also download a SQLite snapshot and edit site
  settings from `/admin`.
- See [DEPLOYMENT.md](DEPLOYMENT.md) for Docker Compose, systemd, reverse proxy
  TLS, backups, and multi-architecture builds.
- See [TEMPLATES.md](TEMPLATES.md) for portable private templates and
  [PLUGINS.md](PLUGINS.md) for adding commands and UI extensions.
- The full HTTP API table and architecture notes live in the
  [README](../README.md#api).
