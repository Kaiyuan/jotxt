# Changelog

All notable changes to JOTXT are documented here. The application and the
companion browser extension are versioned separately; both are listed below
when a release spans the two repositories.

## 0.0.6 — 2026-12-22

### Release summary

JOTXT 0.0.6 adds a complete **formatting toolbar** that stays collapsed until opened, a **Plain text** editing mode saved to account preferences, and a configurable **1–4 note limit** for side-by-side panes. It also documents Docker Compose deployment and direct release installer downloads, updates the usage guides and five-language project site, and bumps the default application version to `0.0.6`.

### Editor and formatting

- Added a sticky **formatting bar** above the note blocks, collapsed to a compact **Formatting** button by default and expanded on click. It provides a complete set of buttons for block styles (text, headings, lists, to-do, quote, callout, code, table, divider) and inline formatting (bold, italic, strikethrough, inline code, links), highlights the active block style, and inserts a localized placeholder for collapsed selections. Mobile widths use a compact multi-row grid with larger touch targets and no horizontal scrolling.
- Added a **Plain text** editing mode alongside the default **Rich text** mode. Plain-text blocks show and edit raw Markdown source without inline rendering or automatic Markdown conversion, paste stays plain, and toolbar or shortcut formatting inserts Markdown markers. Switch modes from the format bar or **Settings → Appearance**; the choice is saved to account preferences and synced across devices.
- Added the `editorMode` preference (`rich` default or `plain`) to the preferences API and normalization, and localized all toolbar, formatting, and editing-mode labels in English, Simplified Chinese, Traditional Chinese, Japanese, and Korean.
- Public note code blocks now include a language header and a one-click **Copy** button with localized copied/failure feedback, matching the editor's code copy control.

### Workspace and panes

- The multi-column view has a **Maximum notes side by side** setting (1–4 panes, default 2) in **Settings → Appearance**. The active note is always included, the visible pane window shifts to keep it in view when it changes, and choosing 1 keeps a single-pane layout even on wide screens.

### Documentation and packaging

- Added a Docker Compose service configuration to the README covering the published image, port and data-volume defaults, environment, host-user mapping, and healthcheck.
- Deployment guides and the project site now show direct release download links for `install.sh` and `install.ps1` instead of instructing users to clone the repository.
- Added an illustrated hero image to the README, and updated the README, Markdown usage guides, and five-language project site documentation for the formatting toolbar and plain-text mode.
- Updated the default application version, Docker build arguments, Compose defaults, install examples, documentation preview, and template sample to `0.0.6`. The companion browser extension remains at version `0.0.4`.

### Fixes

- Embedded the JOTXT application icon group (16, 32, 64, 120, 192, and 256 px) and an `asInvoker` manifest into the Windows amd64/arm64 executables so Explorer, shortcuts, and the taskbar show the project icon without requiring administrator privileges. Added `scripts/gen-winres.py` and committed the generated `rsrc_windows_*.syso` objects.
- Fixed the browser setup wizard's language chooser so the five language cards receive `id`/`label` fields in the embedded JSON and render and select correctly.
- Hardened the Windows tray integration: the tray icon is loaded from the embedded icon resource with an in-memory PNG fallback, notification-area registration retries when Explorer is not ready, `TaskbarCreated` re-registers the icon after a shell restart, and the tray message loop stays on one OS thread.

## Companion extension 0.0.4 — 2026-12-19

### Appearance

- Added selectable **Warm**, **Cool**, and **Gray** color palettes to JOTXT Web Clipper settings. The choice applies to both the popup and settings pages, follows the browser's light/dark preference, and is stored locally. Existing installs default to Warm.
- Localized the palette labels and hints in English, Simplified Chinese, Traditional Chinese, Japanese, and Korean.

### Compatibility

- Added an explicit extension-pages content security policy so Firefox can reach HTTP JOTXT servers on local and LAN addresses without upgrading requests to HTTPS.
- Updated the extension documentation and packaging scripts for the new palette stylesheet and version `0.0.4`.

## 0.0.5 — 2026-12-16

### Release summary

JOTXT 0.0.5 adds persistent note tabs with responsive side-by-side split panes, local file insertion with a per-note attachments list and quick preview, a complete first-run setup and service launcher experience with Windows tray integration, and an upgraded Go 1.27.5 toolchain with the latest security fixes. It also strengthens `/media/` serving so uploaded HTML, SVG, scripts, and unknown files are always downloaded as opaque files instead of running on the JOTXT origin.

### Toolchain and security

- Updated the required Go version from 1.24 to the latest stable release, Go 1.27.5, including its December 2026 security fixes. `go.mod`, the Docker build image (`golang:1.27.5-alpine`), CI/release setup via `go-version-file`, and native-build documentation now all require Go 1.27.5 or newer.

### Local attachments and quick preview

- The editor **Insert file** picker now accepts local files from the computer in addition to stored account files. Multiple files can be selected or dropped at once, uploads show progress and per-file errors, and files up to 32 MB are stored under randomized names. Images and videos become media blocks; PDFs, audio, text, and other files become Markdown links.
- Added a `POST /api/attachments` endpoint for signed-in users. The response preserves the original filename and content type for insertion labels, while `/api/me/files` now includes `contentType` so attachment lists and previews know how to render stored files.
- Every note now shows an **Attachments** section at the bottom listing the deduplicated media referenced by its cover, blocks, props, and Markdown links. Cards show an image thumbnail or type icon, original label, extension, and size.
- Clicking an attachment opens a **quick preview** modal for images, video, audio, PDFs, and plain-text files. Text previews show the first part of the file; unsupported or active file types (HTML, SVG, archives, etc.) show a clear download fallback. Escape, overlay click, and the close button dismiss it.
- Media serving from `/media/` now uses a strict inline allowlist for images, video, audio, PDF, and plain text with `nosniff`; HTML, SVG, scripts, and unknown files are always served as opaque `application/octet-stream` downloads so uploaded local files cannot execute on the JOTXT origin.
- Added five-language strings for local uploads, attachment lists, and quick previews, updated the service worker precache, and documented the new endpoint and UI behavior.

### Note tabs and split panes

- Notes now open in persistent **note tabs** so several notes can stay open at once. Opening another note adds a tab; clicking a tab or pane switches the URL, top bar, and active editor. Tabs can be closed from the tab strip or pane header, closed tabs select their neighbor, and the open tab list is restored after a reload per account.
- On wide browsers (≥1180px), open notes are shown side by side in a responsive multi-column pane grid with independent scrolling, headers, save indicators, and close buttons. Narrower browsers keep the tab strip and show the active note in a single pane.
- Each tab has its own editor session: blocks, title autosave, undo/redo history, dirty state, and realtime refresh are independent, and switching tabs or leaving the workspace flushes pending edits without overwriting other open notes.

### First-run setup and launcher

- Added a guided first-run setup wizard that asks for the interface language first, then continues in that language: data folder (default `Documents/jotxt`), local port (default `58680`), automatic China/global region detection, and an optional China acceleration mode for Go proxies and release downloads. Setup saves `~/jotxt.conf` (overridable with `JOTXT_CONFIG` or `-config`) and creates the data folder.
- Added `jotxt init` / `init --web` to re-run the wizard, either in the terminal or in a local browser setup page. The browser page uses the same saving flow and shows the saved configuration path and desktop shortcut.
- Added launcher commands `start`, `stop`, `restart`, `status`, `run`/default, `update`, `version`, and `help`. Background services wait for `/api/health`, show the URL and PID, and keep `jotxt.pid` and `jotxt.log` in the data folder. Legacy `-addr`, `-db`, and `JOTXT_ADDR`/`JOTXT_DATA_DIR`/`JOTXT_DB` overrides remain supported, and Docker/non-interactive runs without a config keep the `./data` and `:58680` defaults.
- Added `jotxt update` (and `--check`): checks GitHub Releases, compares semantic versions, downloads only when newer, and uses the configured mirror with direct fallback. Tracked processes are stopped before replacing the binary and restarted afterwards when they were running.
- Region detection uses an explicit `JOTXT_REGION` override, a short network lookup, then timezone/locale heuristics.

### Windows desktop integration and installers

- Added Windows binaries built with the GUI subsystem (`-H=windowsgui`) so JOTXT runs without a CMD window. The tray icon opens JOTXT in the browser on double-click and shows a localized right-click menu with **Open**, **Check for updates**, and **Exit**; update checks download a newer release, replace `jotxt.exe`, and restart the tray process.
- Completing the setup wizard on Windows creates a `JOTXT.url` desktop shortcut pointing at the local port. Terminal launches attach to the existing console; double-click launches open the browser setup wizard instead.
- Added `scripts/install.ps1` for one-key Windows installation: downloads the matching amd64/arm64 release (with mirror fallback), installs to `%LOCALAPPDATA%\Programs\JOTXT\jotxt.exe`, adds it to the user PATH, runs first-run setup when needed, and starts JOTXT in the tray. Updated `scripts/install.sh` to seed the wizard defaults and use `~/jotxt.conf`.
- Updated the release workflow and `make cross` to build Windows amd64/arm64 binaries and attach `install.ps1`. Updated the README, deployment guide, and five-language project site.

### Documentation and packaging

- Updated the default application version, Docker build arguments, Compose defaults, install examples, documentation preview, and template sample to `0.0.5`. The companion browser extension remains at version `0.0.3`.

## 0.0.4 — 2026-12-15

### Appearance and navigation

- The **Unfiled** sidebar group is now collapsible like folders, and every sidebar note group starts collapsed. Expanded and collapsed folder state is stored in account preferences and synchronized live across tabs and devices.
- Clicking the **Pages** heading opens a new **All pages** manager at `/pages`. It lists every note, shows folders at the top as drop targets, supports dragging notes onto folders or using each row's folder menu to recategorize them, and opens the folder note view when a folder card is clicked.
- Folder rows now distinguish single-click expand/collapse from double-click open. The folder view uses the cover-card gallery with a remembered Grid/List switch, and the sidebar footer is compact with the GitHub link labelled by the version number. The duplicate top-bar settings button was removed.
- Added a **Statistics** page with page, word, block, and writing-streak metrics, a words chart, tag distribution, a month calendar with a daily agenda, and a sixteen-week activity heatmap.
- Home's **Jump back in** cards and the All pages list use cover thumbnails. Tag entry stays active after Enter so several tags can be added in a row.
- Added **Set as daily page** / **Remove daily page** to the page actions menu. The chosen note is stored in account preferences and drives the sidebar Daily Jots shortcut, Home composer default, and Quick Jot default across devices.

### Editor and Markdown

- Existing blocks can now change format from the **Turn into** block actions menu: text, headings, lists, to-do, quote, callout, code, table, and divider, preserving content and Markdown. The actions button is also available beside the focused block on mobile.
- Inline Markdown now renders for newly edited text-block content: typing or pasting Markdown formats as you edit, Enter and blur keep the Markdown source intact instead of escaping it, and edits after bold, inline code, or link content stay outside the previous formatting. Nested inline formatting markers serialize cleanly.
- Mouse drag selection can span multiple blocks for copy, cut, delete, paste-over, and typing replacement, with a selection overlay painted above the editor.
- Every block type has an editing path: image and video captions edit inline, web clips have editable captions and can convert into editable blocks, and dividers expose a style control.
- The mobile editor toolbar keeps its action buttons on a single line with no label wrapping and scrolls horizontally so every action remains reachable.
- Code blocks now accept custom language names in the editable language picker while presets keep live syntax highlighting and unknown languages render as plain text.

### Public notes, files, and storage

- Public profiles now expose folder and tag navigation with `/u/{username}?folder=…` and `?tag=…` filters; public note pages show folder and tag links, and counts include only public, non-trashed notes.
- Permanently deleting a note can also remove images and files used only by that note, while shared files are kept. Trash keeps files until purged, and purge/admin deletion cleans up unreferenced files.
- Moved the file manager from account settings to the sidebar **Files** view, with remembered Grid/List layouts, image thumbnails, file-type labels, size, usage badges, note references, and one-click cleanup of unused files.
- Added **Insert file** to the editor toolbar to reuse stored files as media blocks or links.

### Documentation and packaging

- Added an illustrated usage guide covering workspace basics, the browser extension, API automation, and iOS Shortcuts quick capture. It is available as Markdown in English and Simplified Chinese and as a localized page on the project site in all five languages, linked from the README, project-site navigation, and footer.
- Published **JOTXT Web Clipper** on the Chrome Web Store and Firefox Add-ons, and added both store listing links across the README, usage guides, project site, deployment notes, privacy page, and extension documentation.
- The static interface preview now has a Warm/Cool/Gray switcher in its top bar and a palette specimen section that renders the same workspace fragment in light and dark for all three palettes.
- Updated the default application version, Docker build arguments, Compose defaults, install examples, documentation preview, and template sample to `0.0.4`.

### Companion extension 0.0.3

- JOTXT Web Clipper now supports Firefox alongside Chrome and Edge: promise-based `browser.*` API compatibility, a Firefox MV3 event-page background, a cross-browser root manifest with a Gecko ID, Firefox Add-ons publication, and browser-specific Chrome/Firefox packaging ZIPs.

## 0.0.3 — 2026-12-14

### Appearance and preferences

- Added two new palettes alongside the original warm paper theme: a cool
  slate-and-mist palette with ice-blue accents, and a graphite grayscale
  palette with neutral accent and chart colours. All three cover light, dark,
  OLED mobile, and auth screens.
- Theme, palette, interface language, page width, text size, reduced motion,
  and sidebar state are now stored on the server per account and synchronized
  across devices. Changes apply immediately in other open tabs and browsers
  through the live event stream.
- Existing accounts adopt the preferences of the first browser that opens them
  after the upgrade; later devices inherit the same settings.
- Updated settings copy in all five languages to explain that preferences are
  saved to the account rather than only to the current browser.

### Code blocks

- Added a language picker with live syntax highlighting in the editor and on
  public notes. Supported formats include JavaScript, TypeScript, Python, Go,
  Java, C, C++, C#, JSON, YAML, HTML, CSS, SQL, Shell, and Markdown, plus plain
  text.
- Comments, strings, numbers, keywords, types, functions, tags, attributes, and
  variables use distinct palette-aware colours, with darker token colours on
  light public pages.
- Fixed code blocks becoming impossible to edit or delete. Syntax colours are
  rendered directly inside the editable block and the caret is restored after
  each update, so typing, selection, undo, paste, and deletion work normally.

### Account portability

- Settings → Account now exports every owned note as a ZIP of portable Markdown
  files, an `attachments/` folder with relative links, and a `jotxt.notes` v1
  manifest that restores blocks, covers, folders, tags, and icons losslessly
  on another JOTXT installation.
- Imports accept JOTXT archives, ZIP files of Markdown documents, and single
  Markdown files from other notes apps. Folders are recreated, front-matter
  tags and covers are read, attachments are copied into the importing account,
  and all imported notes are private.
- Archive imports reject path traversal and oversized or excessive entries,
  validate uploaded media, and never modify or overwrite existing notes.

### Packaging and documentation

- Release automation now publishes only the plain version tag and `latest` to
  Docker Hub; the duplicate `v`-prefixed version tag is no longer generated.
- Added ready-to-upload Chrome Web Store screenshots, small and marquee
  promotional tiles, and a store icon for the companion extension.
- Updated the default application version, Docker build arguments, Compose
  defaults, install examples, documentation preview, and template sample to
  `0.0.3`.

## 0.0.2 — 2026-12-13

### Editor and Markdown

- Added a full inline Markdown subset: bold, italic, strikethrough, inline
  code, links, autolinks, and backslash escapes, with matching rendering on
  public pages.
- Added GitHub-flavoured Markdown tables with alignment, an editable table
  source view, a `/table` slash command, and escaped-pipe support.
- Pasting a Markdown document now creates headings, paragraphs, lists, tasks,
  quotes, code fences, dividers, and tables as separate blocks.
- Pasting an HTML article now analyses the page structure and creates separate
  heading, paragraph, list, task, quote, code, table, image, video, and figure
  blocks. Plain-text articles without blank lines are split at sentence
  boundaries.
- Images already present in a note can be chosen as the page cover from the
  cover picker.
- AI results and Markdown paste now share the same block and inline renderer.

### Browser clipping and extension API

- Web clips can be stored as structured blocks instead of one opaque snapshot:
  headings, text, bullets, numbered lists, to-dos, quotes, code, dividers,
  tables, images, and videos.
- The extension downloads page media and uploads it through
  `POST /api/extension/v1/media`. Files are stored per user under
  `data/files/<userID>/` and referenced as `/media/...`; remote image URLs
  remain a fallback.
- Image and video blocks validate their sources on storage and degrade to a
  text block instead of leaving an empty frame.
- The cover picker also lists images from clipped notes, including video
  posters and local images from legacy web clips.

### Public notes

- Public profile and note pages now support light and dark themes, following
  the system preference by default and remembering an explicit choice. Mobile
  dark mode keeps the OLED black palette.
- Added a five-language switcher for public pages: English, Simplified Chinese,
  Traditional Chinese, Japanese, and Korean. The choice is stored in a cookie
  and `Accept-Language` is used as a fallback.
- Public responses send `Vary: Accept-Language, Cookie` so shared caches do not
  mix localised pages.
- Fixed light and dark styling for public code blocks, including inline code
  inside code blocks.
- The public-page brand link now returns to the author's public profile instead
  of the application root.

### Fixes

- Fixed the "Browse all" link for templates on the home page.
- Fixed the mobile home composer destination selector: long page titles no
  longer push the "Save to" control outside the composer, and the control can
  no longer overflow vertically when system text is enlarged.
- Fixed Markdown table parsing when a cell contains a literal pipe character.

### Documentation and packaging

- Added a public privacy policy for the browser extension.
- Documented Chrome Web Store privacy answers and beta release requirements.
- Added clean ZIP packaging and optional CRX signing on Linux, macOS, and
  Windows, including PowerShell fixes for Windows PowerShell 5.1.
- Updated the default application version, Docker build arguments, Compose
  defaults, install examples, documentation preview, and template sample to
  `0.0.2`.

### Companion extension 0.0.2

- Marked the Chrome Web Store build as beta while keeping the display name
  `JOTXT Web Clipper`.
- Added structured clipping with media import, table/text fallbacks, and page
  tag conversion into note blocks.
- Added folder selection, the public privacy policy, packaging scripts, and
  optional verified CRX uploads using the project signing key.
- Fixed Windows PowerShell packaging for switch parameters and native stderr.

## 0.0.1 — 2026-12-12

- Initial public release: self-hosted multi-user workspace, first-run admin
  setup, Argon2id authentication, sessions, API keys, admin panel, folders,
  public notes, PWA/offline support, plugins, portable templates, and
  GPL-3.0-or-later licensing.
