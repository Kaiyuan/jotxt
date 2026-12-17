# JOTXT — UI Design & Visual System

This document describes the interface language used by JOTXT, how the design tokens map to components, and the visual assets that ship with the app. It is the practical companion to `JOTXT_Brand_Kit/guidelines/Brand-Guidelines.md`.

For a static inventory of every interface element, open [`ui-preview.html`](ui-preview.html) in a browser. It links the same stylesheets and assets, switches between light and dark themes across the warm, cool, and grayscale palettes, and works directly from disk without a server.

---

## 1. Design intent

JOTXT should feel like a sheet of paper that happens to be software.

1. **Quiet by default.** The interface recedes; the writing is the loudest thing on screen.
2. **Fast to capture.** A thought should be one keystroke or one click away.
3. **Warm by default, not cute.** Charcoal, ivory, and a single beige accent, with optional slate-and-mist cool and graphite grayscale palettes. No gradients, no glassmorphism, no decorative chrome.
4. **Structured, not rigid.** Blocks provide rhythm without turning notes into a form to fill out.
5. **Boring infrastructure, considered surface.** The Go backend stays invisible; every visible detail is deliberate.

The tagline **“Just jot it down.”** is used as a quiet sign-off, never as a headline competing with the user's content.

---

## 2. Brand foundation

### 2.1 Palette

Raw brand values:

| Token | Value | Role |
| --- | --- | --- |
| Charcoal | `#171717` | Primary ink, primary buttons, code surface |
| Beige | `#D9B994` | Accent, covers, marks, focus warmth |
| Ivory | `#F5F3EF` | Brand canvas, light surfaces |
| Soft gray | `#D9D9D9` | Dividers, muted marks |
| Silver | `#ECEAE6` | Secondary surfaces, quiet fills |

Semantic light theme:

| Token | Value | Used for |
| --- | --- | --- |
| `--bg` | `#FFFFFF` | App and content background |
| `--bg-subtle` | `#F2EFE9` | Sidebar and sunken bands |
| `--surface` | `#FFFFFF` | Cards, composer, modals |
| `--surface-subtle` | `#FAF8F4` | Footers, input wells |
| `--surface-hover` | `#EDE9E2` | Hover fills |
| `--surface-active` | `#E5DFD4` | Selected nav |
| `--ink` | `#1B1A18` | Primary text |
| `--ink-soft` | `#46413A` | Secondary text |
| `--muted` | `#7A7369` | Descriptions |
| `--faint` | `#A59D91` | Metadata, placeholders |
| `--line` | `#E4DFD6` | Hairlines |
| `--line-strong` | `#D2CABD` | Emphasised borders |
| `--accent` | `#D9B994` | Accent fills |
| `--accent-strong` | `#B78B57` | Focus rings, active marks |
| `--accent-soft` | `#F3E7D7` | Callout background |
| `--danger` | `#B4543F` | Destructive actions |
| `--success` | `#4F7A5B` | Save confirmation |
| `--chart-1` | `#B78B57` | Primary series, peak bar, streak |
| `--chart-2` | `#D9B994` | Secondary series |
| `--chart-3` | `#4E6F86` | Tertiary series |
| `--chart-4` | `#D2CABD` | Neutral series |

Semantic dark theme:

| Token | Value |
| --- | --- |
| `--bg` | `#131211` |
| `--sidebar` | `#171614` |
| `--surface` | `#1E1C19` |
| `--surface-subtle` | `#23211D` |
| `--surface-hover` | `#2A2722` |
| `--ink` | `#F2EEE7` |
| `--muted` | `#9E9588` |
| `--line` | `#2E2A25` |
| `--accent-strong` | `#E8CDAA` |
| `--chart-1` | `#E8CDAA` |
| `--chart-2` | `#D9B994` |
| `--chart-3` | `#8BACBF` |
| `--chart-4` | `#3D372F` |

Desktop dark mode defaults to warm charcoal. Accent colours are lightened just enough to keep text contrast on dark surfaces.

### 2.1.1 Cool palette

Settings → Appearance → Color palette offers **Warm** (the default), **Cool**, and **Grayscale**. The preference is stored per account and switches the `data-tone` attribute on `<html>`; all palettes share the same spacing, type, and semantic roles, so components do not need per-tone variants.

| Token | Cool light | Cool dark |
| --- | --- | --- |
| `--bg` | `#FFFFFF` | `#0D141B` |
| `--sidebar` | `#EEF3F7` | `#111A22` |
| `--surface` | `#FFFFFF` | `#16222C` |
| `--ink` | `#16202A` | `#EEF4F9` |
| `--muted` | `#6C7A88` | `#94A3B1` |
| `--line` | `#DBE3EB` | `#263440` |
| `--accent` | `#9DC1DC` | `#8FB6D4` |
| `--accent-strong` | `#4A7FA8` | `#B3D2E8` |
| `--accent-soft` | `#E2EDF6` | `#1D2F3E` |
| `--chart-1` | `#4A7FA8` | `#B3D2E8` |
| `--chart-3` | `#6FA392` | `#83B7A5` |

Cool dark uses blue-black rather than the warm charcoal of the default palette. On phones and tablets it keeps the OLED-first rule: true-black canvas, blue-tinted near-black surfaces, and softly muted text.

**Grayscale** replaces the accent with graphite and silver steps. Light mode uses a `#FFFFFF` canvas, `#F1F1F1` sidebar, and `#5F5F5F` accent-strong; dark mode uses `#141414` / `#1F1F1F` surfaces with `#E0E0E0` accents. Charts become neutral luminance steps. Danger keeps a muted clay red so destructive actions stay recognisable.

On phones and tablets (`max-width: 960px` or a coarse pointer), the default dark mode switches to an OLED-first palette: `--bg` and `--sidebar` are true black (`#000000`), surfaces sit at `#0B0B0B`–`#222222`, and text uses soft greys (`#E6E6E6`, `#C9C9C9`, `#9A9A9A`, `#7A7A7A`) instead of pure white. Primary buttons, the boot screen, and the mobile auth brand panel avoid large bright areas so unlit OLED pixels stay off and low-light use stays comfortable.

### 2.2 Typography

- **Family:** Inter Variable, hosted locally at `web/assets/fonts/InterVariable.woff2`, with the system stack (`-apple-system`, `SF Pro Text`, `Segoe UI`) as fallback. CJK fallbacks (`PingFang`, `Hiragino`, `Noto Sans CJK`, `Microsoft YaHei`, `Malgun Gothic`) follow so translated UI text keeps native glyphs and metrics.
- **OpenType features:** `cv05`, `cv11`, `ss01` are enabled for a calmer lowercase `l` and clearer numerals.
- **Weights:** 420 body, 500–540 UI labels, 590–640 titles, 670–690 page title.
- **Type scale:**

| Role | Size | Weight | Notes |
| --- | --- | --- | --- |
| Page title | `2.55rem` | 680 | Tight tracking `-0.038em` |
| Block heading 1 | `1.9rem` | 670 | Editor section title |
| Block heading 2 | `1.34rem` | 640 | |
| Block heading 3 | `1.08rem` | 620 | |
| Body / block | `1rem` | 420 | Line height `1.72` |
| UI body | `0.9375rem` | 420 | App baseline |
| Card title | `0.875rem` | 590 | |
| Meta / labels | `0.69–0.75rem` | 500–580 | Uppercase eyebrows use `0.65rem` + `0.11em` tracking |

The editor is set in a narrow 748px measure (920px in wide mode) so line length stays comfortable at any viewport.

### 2.3 Space, radius, elevation

- Spacing follows a 4px base rhythm; primary steps are 4, 8, 12, 16, 24, 32, 48, 64.
- Radii: `6px` controls, `9px` inputs, `12px` cards, `16px` panels, `22px` modals, full pills.
- Shadows are warm and low-contrast:
  - `--shadow-xs` for buttons and small chips.
  - `--shadow-sm` for hovered cards.
  - `--shadow-md` for popovers.
  - `--shadow-lg` for modals and mobile drawers.
- Borders do most of the separation work; shadows are reserved for elevation that implies interaction.

### 2.4 Motion

- Standard durations: `140ms` for small state changes, `190ms` for panels and overlays.
- Easing: `cubic-bezier(0.22, 1, 0.36, 1)` — fast out, soft landing.
- Motion is limited to opacity, small translate, and scale (≤ 1.03). Nothing bounces or loops.
- `html[data-motion="reduced"]` collapses all animations and transitions to `0.001ms`, including smooth scrolling.

---

## 3. Layout system

```
┌───────────────┬─────────────────────────────────────────────┐
│               │ Topbar 56px                                 │
│  Sidebar      ├─────────────────────────────────────────────┤
│  282px        │                                             │
│               │   View (home / editor / templates / trash)  │
│               │                                             │
│               │   Editor measure: 748px (920px wide)        │
└───────────────┴─────────────────────────────────────────────┘
```

- **Sidebar:** 282px fixed on desktop; fixed drawer under 960px, opened by the topbar menu button and dismissed by the scrim or `Escape`.
- **Topbar:** 56px, breadcrumb on the left, save state and utilities on the right. On mobile the breadcrumb collapses to the current view name.
- **Editor:** centred measure with 4.25rem side padding on desktop, 2rem at ≤900px, 1.1rem at ≤700px. The right-hand outline is hidden below 1280px.
- **Note tabs:** the page workspace starts with a compact tab strip (icon, title, close button, unsaved dot) and a trailing new-note button. At ≥1180px, multiple open tabs render as a responsive multi-column pane grid with per-pane headers, save state, close buttons, and independent scrolling; narrower viewports show only the active pane and switch it from the strip.
- **Breakpoints:** `1180px` (multi-column note panes on), `1280px` (outline off), `960px` (drawer navigation), `700px` (single-column cards, compact composer, hidden block gutters).
- **Density:** `comfortable` (default) and `wide` (920px editor) are user preferences persisted in `localStorage`.

---

## 4. Surfaces and components

### 4.1 Sidebar

- Brand lockup: symbol tile + `JOTXT` wordmark + “QUICK NOTES · SELF-HOSTED”.
- Search field doubles as the command palette trigger (`⌘K`).
- Primary **New page** button in charcoal, full width.
- Navigation: Home, Daily Jots, Statistics, Templates, Files, Trash, and Admin for administrators.
- **Pages** tree with folders: collapsible folder rows, page counts, inline folder creation, rename/delete actions, and drag-and-drop of pages into folders or Unfiled. A single click expands or collapses a folder; a double click opens its note browser in the right pane.
- Navigation also includes a **Statistics** destination with metrics, charts, a calendar agenda, and a heatmap, plus a **Files** destination for the account storage manager and file picker in grid or list view.
- **Pages** rows keep ordered recency, pin marker, page icon, and pin action on hover.
- Footer: a compact signed-in user row with sign-out, then a GitHub repository link labelled with the version number, and the settings button. Server engine, database, page/word counts, and sync details live in Settings → Workspace, so the sidebar footer stays short.
- Active page uses a beige tint plus a 2px charcoal edge marker, not a heavy fill.

### 4.1a Folder view

- Opening a folder (double-click in the sidebar) shows its notes in the right pane using the same three-column cover-card scale as the template gallery. Each card uses the note cover when present and falls back to the page icon on a quiet accent field; cards without covers keep a larger centred icon.
- A Grid/List toggle sits at the right of the action row and remembers the choice per browser. List mode shows a compact thumbnail, title, tags, and relative update time in a single table.
- Cards show title, two-line preview, up to three tags, and relative update time. The header carries the folder name, note count, New note, Back home, and layout controls.

### 4.2 Topbar

- Breadcrumb: `Workspace / Page` with the current page title truncated gracefully.
- Save state is a pill: “Saved to local”, “Saving…”, or an error state. On mobile it collapses to an icon.
- Utility actions: undo, redo, share/copy link, more menu.
- The page menu includes **Move to folder**, public/private visibility, public link, duplicate, export, and Trash.
- In templates/trash the primary action becomes **New page** or **Blank page**.
- New-note actions open the template picker; the gallery keeps a direct blank-page action.

### 4.3 Home

The home screen is a capture surface first:

1. **Eyebrow:** weekday, date, and “LOCAL-FIRST WORKSPACE”.
2. **Greeting:** time-aware (“Good morning / afternoon / evening”) and a one-line promise.
3. **Composer:** large “What's on your mind? Jot it down…” field; destination picker (Daily Jots by default or another page); save/new-page mode; `Jot it` primary action.
4. **Jump back in:** recent page cards use the same cover-first rhythm as the template strip: a cover image or quiet accent fallback, an overlapping page icon, then title, relative time, preview, and tags. Three cards sit in a row on wide screens; below 1100px the layout becomes two columns with the latest card spanning both.
5. **Start from a template:** compact cover thumbnails with one-click use, plus a searchable picker for the full catalog.

Empty recents show an illustration and a short prompt rather than an empty grid.

### 4.4 Editor

Order of elements:

1. Optional cover image, 12.5rem tall, with hover actions to change or remove it.
2. Meta line: date, “Edited …”, tags, `+ Tag`. Pressing Enter in the tag input commits the tag and keeps a fresh tag input focused for continuous entry.
3. Page icon button (dashed border when empty) and title.
4. Byline: word count, block count, updated time.
5. Toolbar: add cover, add icon, add tag, insert file, quick jot. The insert-file picker is searchable, reuses stored files, and accepts local computer uploads (multi-select or drag/drop, 32 MB each). It embeds images/videos or links other files as Markdown links.
6. Block list with hover gutter (`+` add, drag handle, block menu).
7. Attachments section (when the note references `/media/` files): a compact header with a paperclip and count, then responsive cards with a thumbnail or type icon, original label, extension/size metadata, and a hover eye affordance. Clicking a card opens the quick-preview modal for images, video, audio, PDF, or text, with a safe download fallback for unsupported/active types.
8. Footer: autosave note, Markdown export readiness, tags, version.
9. Optional outline on wide screens.

The title is auto-focused on a brand-new blank page, so capture starts immediately. Pressing `Enter` in the title moves to the first block.

### 4.4a Note tabs

- Opening a note adds it to the per-account tab strip; clicking a tab or a pane activates it and updates the URL and top bar. Closing a tab saves, removes it, and selects its neighbor (or returns Home when none remain).
- Every tab owns an independent editor session: blocks, title and block saves, undo/redo history, loading/error state, and realtime refresh. Switching tabs flushes pending edits, and the restored workspace reopens stored tabs after a reload.
- The tab strip stays usable on mobile with horizontal scrolling; on wide screens panes sit in columns separated by 1px borders, with page titles scaled slightly down inside split panes.

### 4.5 Block language

| Block | Visual treatment |
| --- | --- |
| Text | Plain 1rem body with 1.72 line height |
| Heading 1–3 | Increasing weight and tight tracking; extra top margin |
| To-do | Circular checkbox; checked items fade and strike through |
| Bulleted list | Small beige/charcoal dot, hanging indent |
| Numbered list | Tabular numerals, hanging indent |
| Quote | 2px beige left rule, soft ink, generous padding |
| Callout | `--accent-soft` panel, rounded 12px, emoji/icon + optional title |
| Code | Dark charcoal panel, language picker, live syntax highlighting, copy button, wrapped lines |
| Media | Editable captions; drag selection can include the whole block |
| Divider | Hover style control, dashed/dotted/thick variants, selectable as a whole block |
| Divider | 1px hairline with vertical breathing room |

Hovering a block reveals the gutter. The drag handle opens a menu for duplicate, copy, delete, and move up/down. `/` opens the command menu anchored to the caret.

### 4.6 Overlays

- **Command palette:** 41rem, search field, grouped results, keyboard hints, footer legend. Results show page/block context and highlighted matches.
- **Slash menu:** anchored under the caret, grouped by “Basic blocks” and “Blocks”, filters by aliases.
- **Quick jot:** 37rem overlay with destination picker, `Enter` to save as a block, `⌘Enter` to create a new page.
- **Settings:** tabs for appearance, account, AI, API, shortcuts, workspace, and about. Appearance exposes interface language, theme, palette, density, text size, reduced motion, the maximum number of side-by-side note panes, and sidebar state; these preferences are stored per account and synced across devices. Account covers email, password, profile URL, and sign-out; AI and API cover provider credentials and personal keys. The standalone **Files** view in the sidebar lists stored media, its note references, unused files, and one-click cleanup. The insert-file picker mirrors the file manager's image/video thumbnails and adds a dashed local-upload drop zone with progress and error feedback.
- **Confirm modal:** destructive actions use a quiet danger tone rather than a red panel.
- **Quick preview:** centered modal up to 56rem wide with a filename header, download action, and a type-specific body (image contain, video/audio controls, PDF frame, or monospace text preview with a truncation note). The fallback view explains the file must be downloaded. Escape, overlay click, and the close button dismiss it; it uses `data-pane-no-activate` so interacting with a preview in split panes does not switch the active note.
- **Toasts:** bottom-centre charcoal pill with icon; success/error variants; auto-dismiss.

### 4.7 Templates and Trash

- The catalog contains sixteen curated templates across work, personal, learning, planning, health, travel, and engineering.
- Templates use a three-column gallery at desktop widths, two at ≤960px, one at ≤700px. Covers are 7.5rem tall, with the page icon overlapping the cover edge.
- Each card shows title, description, tag, and a use affordance on hover. The new-note picker uses a two-column card grid, a search field, tag filters, and a folder selector; it collapses to one column on mobile.
- Template titles and descriptions are localized in the picker; the body content is an English starting point that becomes a normal editable page.
- Trash lists deleted pages with restore and permanent-delete actions; permanent delete requires confirmation.

### 4.8 Data and calendar

The content surface is pure white in the light theme so charts and tables sit on the same paper as the writing. Data components reuse the standard card, border, and type tokens; there is no chart library and no canvas element.

- **Metric tiles:** label with icon, oversized value, delta with `arrow-up` / `trending-up`, and a 24px sparkline. Four tiles fit a row, two at ≤720px, one at ≤460px.
- **Bar chart:** CSS-height bars on a hairline grid, values above and weekday labels below. The peak day uses `--chart-1`; other bars use a 46% beige mix.
- **Donut:** `conic-gradient` ring with an inner cutout, centred total, and a legend with swatches and counts. The four series map to `--chart-1…4`.
- **Calendar:** Monday-first month grid, muted adjacent-month days, beige today pill, ink selected day, and up to three beige note dots per day. Navigation uses icon buttons plus a `Today` chip.
- **Agenda:** pairs with the calendar for the selected day; time, title, source, and word count per entry.
- **Heatmap:** seven rows per week, 16 weeks wide, five levels from `--surface-hover` to `--chart-1`, with a Less/More legend.

`--chart-1` through `--chart-4` are defined for both themes so the palette keeps the same meaning in light and dark mode. Data components are presentation-only for now; the preview in `docs/ui-preview.html` renders them with static sample values.

### 4.9 Language and localization

- **Locales:** English (`en`), Simplified Chinese (`zh-Hans`), Traditional Chinese (`zh-Hant`), Japanese (`ja`), and Korean (`ko`).
- **Switching:** Settings → Appearance → Language. The choice is stored per account, applied instantly, and reflected in `<html lang>`. A local copy is kept for first paint on the auth screen. On first visit the app follows `navigator.languages`.
- **Scope:** Interface chrome only — navigation, toolbars, menus, placeholders, accessible labels, status messages, toasts, and empty states. Page titles, block text, and tags are user content and are not rewritten. Template picker titles and descriptions are localized metadata; the seeded block content stays as written.
- **Dates and counts:** long and short dates and clock times use `Intl.DateTimeFormat`; relative times and plurals use the locale dictionaries, with `Intl.NumberFormat` available for numeric values.
- **Implementation:** a single plain ES module at `web/js/lib/i18n.js` holds a reactive locale and the five dictionaries. Preference values are `en`, `zh-CN`, `zh-TW`, `ja`, and `ko`; `<html lang>` uses the matching `zh-Hans` / `zh-Hant` tags. Components call `t(key, params)` in templates; no bundler or runtime dependency is added.
- **Preview:** `docs/ui-preview.html` §10 · Languages includes a live locale switcher, a translated app sample, and a side-by-side interface glossary.

### 4.10 Authentication and public notes

- **First run:** a split auth canvas — charcoal brand panel on the left, a single ivory form card on the right. The same layout handles sign-in, first-admin setup, and invitation registration.
- **Language:** the auth page has its own language selector and persists the choice into the same `jotxt.preferences` record as the app.
- **Public profile:** `/u/{username}` lists only that user's public notes in the standard card rhythm, with folder and tag chips above the list. Counts and filters are derived only from public notes; folder and tag filters are bookmarkable query URLs. The page keeps a compact JOTXT header, a single-column measure, and a quiet footer.
- **Public note:** `/u/{username}/{slug}` renders the note server-side with the same warm type scale, callouts, quotes, to-dos, and code cards as the editor. Its folder and tags appear as links to the matching browse views. All note content is escaped; the page is read-only and has no editor chrome.
- **Private by default:** the site root never exposes a public feed. Unauthenticated visitors see the sign-in page; public notes are reached only through their user URL.

### 4.11 Live sync

- Open tabs subscribe to `/api/events` with Server-Sent Events. Another device's save refreshes the current page, lists, folders, and Trash without a manual reload.
- The originating tab ignores its own events via a per-tab client ID. Editing tabs show a quiet conflict toast instead of replacing unsaved text.
- Reverse proxies must disable buffering for `/api/events` and allow a long read timeout.

### 4.12 Admin and account surfaces

- **Admin:** `/admin` uses a page header, a horizontal tab rail, compact metric cards, and quiet bordered panels for users, invitations, email, AI defaults, and data.
- **Users:** each row keeps identity, role, status, AI quota, and actions in one stable grid; destructive actions use the standard confirm dialog.
- **Account / AI / API settings:** the settings modal extends its existing tab rail with Account, AI, and API. Forms use the same field rhythm as appearance settings; generated API keys are shown once in a beige warning panel.
- **AI assist:** the editor toolbar opens a focused modal with page context, quick prompts, a result card, and an explicit insert action. AI output is never inserted without confirmation.

### 4.13 PWA and mobile

- `web/manifest.webmanifest` defines a standalone, installable app with 192/512 icons, a maskable icon, shortcuts, and the JOTXT theme.
- `web/sw.js` precaches the app shell assets and serves an offline page for failed navigations. API and authenticated HTML are never cached.
- App, auth, public-note, and offline pages lock page scaling with `user-scalable=no`, `maximum-scale=1`, `touch-action: pan-x pan-y`, and an iOS Safari gesture guard. The in-app text-size preference remains available.
- Service worker registration happens after the app or auth page loads; HTTPS (or localhost) is required by browsers for installation.

### 4.14 Web clips

- The extension captures a sanitized HTML snapshot with inline typography, colors, spacing, lists, tables, code, and images. The same snapshot is shown in the editor and on public notes.
- A web-clip block is read-only in the editor: a source bar identifies the origin, **Show full clip** expands the snapshot, and block actions (duplicate, copy text, move, delete) still work.
- Server-side sanitization runs before storage and again before public rendering. Scripts, event handlers, forms, iframes, SVG, unsafe URLs, `position`, and URL-loading CSS are removed; only a conservative inline-style allowlist survives.
- Public clips render inside a contained `.pub-webclip` figure with a source footer. Remote images are allowed by CSP and use `referrerpolicy="no-referrer"`.

---

## 5. States

| State | Treatment |
| --- | --- |
| Hover | Subtle surface shift or 2–3px lift; never a colour jump |
| Focus | 2px `--accent-strong` ring with 2px offset via `:focus-visible` |
| Active nav | Beige tint + charcoal edge marker |
| Empty | Muted illustration, short headline, one clear action |
| Loading | Skeleton bars for editor content; boot screen with symbol + tagline |
| Missing page | `not-found.svg`, explanation, back-to-workspace action |
| Offline | Thin banner under the topbar; edits stay in the tab |
| Save | `Saving…` → `Saved to local`; errors surface as a toast and inline state |
| Disabled | 40% opacity, no shadow, `cursor: not-allowed` |

---

## 6. Accessibility

- All controls are real `<button>` / `<a>` elements with visible `:focus-visible` rings.
- Editor blocks expose `role="textbox"`, `aria-label`, and per-block type labels.
- Icon-only buttons carry `title` and `aria-label`.
- `aria-label`, `title`, placeholder, and visible label text all use the active locale, and `<html lang>` updates with the language choice.
- Keyboard paths cover the full app: palette, quick jot, slash menu, block menu, settings, and confirmation dialogs.
- `Escape` consistently closes the topmost overlay.
- Touch targets are at least 1.75rem; mobile block gutters are hidden rather than shrunk below usability.
- Reduced motion is a persisted preference and is also respected through the `data-motion` attribute.
- Colour is never the only signal: checked tasks also strike through, errors also change copy, and selected nav also moves the edge marker.

---

## 7. Visual asset inventory

### Brand marks

| File | Purpose |
| --- | --- |
| `web/assets/brand/jotxt-symbol.svg` | Primary charcoal tile symbol (favicon/boot/OG) |
| `web/assets/brand/jotxt-symbol-transparent.svg` | Symbol without tile, for light surfaces |
| `web/assets/brand/jotxt-symbol-mono.svg` | Single-colour symbol using `currentColor` |
| `web/assets/brand/jotxt-logo-horizontal.svg` | Horizontal lockup on transparent |
| `web/assets/brand/jotxt-logo-horizontal-ink.svg` | Ink lockup for light backgrounds |
| `web/assets/brand/jotxt-logo-horizontal-ivory.svg` | Ivory lockup for dark backgrounds |
| `web/assets/brand/jotxt-logo-reversed.svg` | Reversed lockup |
| `web/assets/brand/jotxt-logo-stacked.svg` | Stacked lockup |

The mark is a 48° rotated bar with a beige dot — a pen stroke and a full stop. It reads at 16px and scales to 1024px without detail loss.

### App icons

| File | Size / purpose |
| --- | --- |
| `icons/favicon.svg` | Scalable favicon |
| `icons/favicon-16.png`, `favicon-32.png` | Browser tabs |
| `icons/favicon.ico` | Legacy favicon |
| `icons/apple-touch-icon.png` | 180×180 iOS home screen |
| `icons/jotxt-icon-charcoal-{16,32,64,120,180,192,512,1024}.png` | Charcoal app icon set |
| `icons/jotxt-icon-ivory-{16,32,64,120,180,192,512,1024}.png` | Ivory app icon set |
| `icons/maskable-512.png` | Android maskable icon with safe padding |
| `icons/og-image.png` | 1200×630 social card |

### Covers

| File | Viewbox | Notes |
| --- | --- | --- |
| `covers/cover-dawn.svg` | 800×240 | Ivory field, beige sun, quiet line pattern |
| `covers/cover-sand.svg` | 800×240 | Beige field, graphite grid and dot |
| `covers/cover-graphite.svg` | 800×240 | Charcoal field, ivory pen stroke, beige dot |
| `covers/cover-forest.svg` | 800×240 | Sage field, layered forest arcs, clay sun |
| `covers/cover-ocean.svg` | 800×240 | Pale blue field, wave lines, soft sun |
| `covers/cover-clay.svg` | 800×240 | Warm clay field, rounded blocks and circle |

Covers use the same mark language as the logo. In narrow template cards the image is anchored left so the wordmark stays legible.

### Illustrations

| File | Viewbox | Used for |
| --- | --- | --- |
| `illustrations/empty-page.svg` | 320×220 | Empty recents and empty page states |
| `illustrations/not-found.svg` | 320×220 | Missing page route |

Illustrations are line-first, with one charcoal stroke and one beige dot. They should never be recoloured outside the brand palette.

### Typography and runtime

| File | Notes |
| --- | --- |
| `fonts/InterVariable.woff2` | 344 KB variable font, weights 100–900 |
| `vendor/vue.esm-browser.prod.js` | Vue 3.5.13 browser ESM build |

### Phosphor-style icon system

`web/js/components/Icon.js` contains a hand-picked set of 24px stroke icons drawn locally (no icon package): navigation, file actions, formatting, checkboxes, search, share, sun/moon, settings, trash, drag, data and chart marks, plus/minus, chevrons, and editor block icons. Icons inherit `currentColor` and use a 1.6–1.8 stroke width.

---

## 8. Copy and tone

- Sentence case for labels and buttons: “New page”, “Add cover”, “Saved to local”.
- Verbs first: “Jot it”, “Browse all”, “Restore”, “Delete forever”.
- Empty states explain what will happen, not what is missing: “A blank page, ready for the next thought.”
- Errors are plain and actionable: “The workspace could not load. Try again.”
- No exclamation marks, no jokes at the user's expense, no productivity guilt.
- The tagline is lowercase in prose (“Just jot it down.”) and uppercase only in the brand lockup.

---

## 9. Design QA checklist

- [x] Light and dark themes use semantic tokens only; no hard-coded page colours.
- [x] Focus rings visible on keyboard navigation and suppressed on pointer focus.
- [x] Editor measure stays readable at 390px, 768px, 1024px, and 1440px.
- [x] Sidebar becomes a drawer below 960px and closes on route change.
- [x] Template covers keep their wordmark legible in narrow cards.
- [x] Modal, palette, and quick-jot footers stay inside the viewport on mobile.
- [x] Reduced motion preference removes transitions without breaking layout.
- [x] Empty, loading, missing, offline, and error states all have copy and an action.
- [x] All five locales render without overflow or untranslated chrome at 1440px and 390px.
- [x] `<html lang>` and the document title follow the selected locale.
- [x] Auth, admin, account, AI, API, and public pages are covered by the same token and language system.
- [x] No third-party fonts, scripts, or icon CDNs at runtime.

---

## 10. References

- `JOTXT_Brand_Kit/guidelines/Brand-Guidelines.md` — canonical brand rules.
- `JOTXT_Brand_Kit/guidelines/design-tokens.css` — original brand token source.
- `web/css/tokens.css` — implemented semantic tokens.
- `README.md` — setup, API, and keyboard reference.
