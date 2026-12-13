# Changelog

All notable changes to JOTXT are documented here. The application and the
companion browser extension are versioned separately; both are listed below
when a release spans the two repositories.

## Unreleased

### Appearance

- Added an optional cool palette alongside the original warm one. Settings →
  Appearance → Color palette lets users choose a palette, with matching light,
  dark, OLED mobile, and auth-screen tokens.
- Theme, palette, language, page width, text size, reduced motion, and sidebar
  state are now stored on the server per account and synchronized across
  devices. Changes apply immediately in other open tabs and browsers.
- Added a graphite grayscale palette with neutral accent, chart, and syntax
  colours, alongside the warm and cool options. All three cover light, dark,
  OLED mobile, and auth screens.
- Code blocks now have a language picker with live syntax highlighting in the
  editor and on public notes. Supported formats include JavaScript,
  TypeScript, Python, Go, Java, C, C++, C#, JSON, YAML, HTML, CSS, SQL, Shell,
  and Markdown, plus plain text. Comments, strings, numbers, keywords, types,
  functions, tags, attributes, and variables use distinct palette-aware colours.

### Fixes

- Fixed code blocks becoming impossible to edit or delete. Syntax colours are
  now rendered directly into the editable block and the caret is restored after
  each update, instead of covering the editor with a transparent overlay.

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
