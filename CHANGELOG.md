# Changelog

All notable changes to JOTXT are documented here. The application and the
companion browser extension are versioned separately; both are listed below
when a release spans the two repositories.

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

### Navigation and organization

- Made the sidebar **Unfiled** group collapsible like folders. All sidebar note groups now start collapsed, and expanded/collapsed state is stored in account preferences and synced across open tabs and devices.
- Clicking the **Pages** heading in the sidebar now opens an All pages management view. It lists every note, shows folders at the top as drop targets, supports dragging notes onto folders (or using each row's folder menu) to recategorize them, and opens the folder note list when a folder card is clicked.
- Added **Set as daily page** / **Remove daily page** to the page actions menu. The chosen note is stored in account preferences and is used by the sidebar Daily Jots shortcut, Home composer default, and Quick Jot default instead of the fixed seeded note.
- Folder rows in the sidebar now distinguish a single click from a double
  click: a single click expands or collapses the folder, while a double click
  opens a folder view in the right pane.
- The folder view lists the folder's notes on the same three-column cover-card
  scale as the template gallery, with title, preview, tags, and updated time,
  plus a new-note action that preselects that folder.
- Added a Grid/List switch to the folder view. The choice is remembered in the
  browser, and list mode shows a compact thumbnail, title, tags, and update time.
- Simplified the sidebar footer to a compact user row, a GitHub repository link
  labelled with the version number, and settings. Engine, database, page/word
  counts, and sync details moved to Settings → Workspace.
- Added a **Statistics** page in the sidebar with at-a-glance page, word,
  block, and streak metrics, a words chart, tag distribution, a month calendar
  with a daily agenda, and a sixteen-week activity heatmap.
- Removed the duplicate settings button from the top-right of the top bar; the
  sidebar settings button is now the single entry point.
- The **Jump back in** cards on Home now use the same cover-first rhythm as the
  template strip: cover image or quiet fallback field, overlapping icon, title,
  relative time, preview, and tags.
- The All pages list on Home now shows cover thumbnails for notes that have a
  cover, while notes without one keep their icon.
- Tag entry now stays active after pressing Enter, moves focus back to a fresh
  tag input, and lets users add several tags in a row without reopening it.

### Editor

- Kept the editor toolbar on a single line on mobile: action buttons no longer wrap their labels or stretch to uneven heights, and the toolbar scrolls horizontally so every action stays reachable.
- Existing blocks can now change format from the block actions menu (**Turn into**): Text, headings, lists, to-do, quote, callout, code, table, divider, and back, preserving the block text and Markdown. The actions button is also available beside the focused block on mobile.
- Inline Markdown now renders for newly edited text-block content: typing or pasting Markdown formats the text as you edit, Enter and blur keep the Markdown source intact instead of escaping it, and editing after a bold/code/link block no longer pulls new text into the previous formatting.
- Mouse drag selection can now span multiple blocks. Selected text can be
  copied, cut, deleted, pasted over, or replaced by typing across paragraphs,
  lists, quotes, code, media, and dividers.
- Every block type now has an editing path: image and video captions are
  editable inline, web clips have an editable caption and can be converted
  into regular editable blocks, and dividers expose a style control.
- Cross-block selection is painted above the editor without merging block DOM,
  so normal per-block editing, inline Markdown, undo, and autosave continue to
  work.

### Code blocks

- Added a language picker with live syntax highlighting in the editor and on
  public notes. Supported formats include JavaScript, TypeScript, Python, Go,
  Java, C, C++, C#, JSON, YAML, HTML, CSS, SQL, Shell, and Markdown, plus plain
  text.
- The language picker is now editable, so code blocks can use any custom
  language name beyond the presets. Unknown languages keep the entered value
  and render with plain highlighting.
- Comments, strings, numbers, keywords, types, functions, tags, attributes, and
  variables use distinct palette-aware colours, with darker token colours on
  light public pages.
- Fixed code blocks becoming impossible to edit or delete. Syntax colours are
  rendered directly inside the editable block and the caret is restored after
  each update, so typing, selection, undo, paste, and deletion work normally.

### Public notes

- Public profiles now expose folder and tag navigation. Visitors can browse a
  user's public notes by folder or tag through the taxonomy chips and URLs such
  as `/u/alice?folder=…` and `/u/alice?tag=…`.
- Folder and tag counts include only public, non-trashed notes, so private
  folders and tags are never exposed. Unknown or private filters return 404.
- Public note pages show their folder and tags, with links to the matching
  filtered views. The public profile API accepts the same filters and returns
  the folder/tag taxonomy.

### Files and storage

- Permanently deleting a note now offers a **Also delete images and files used
  only by this note** option, checked by default. Shared files are kept, and
  the server verifies references before removing anything.
- Moving a note to Trash still keeps its files so it can be restored. Purging
  Trash and administrator page deletion clean up files that no remaining note
  references.
- Moved the file manager from account settings to a **Files** item in the left
  sidebar. It lists every stored image and attachment, its size, and the note
  (or Trash/template) that uses it. Files used by no note are marked unused and
  can be deleted in one confirmed action. Deletion is permanent and cannot be
  undone.
- Added a thumbnail grid view to the file manager alongside the list view, with
  image previews, type labels for other files, size, usage, and note
  references. The chosen layout is remembered in the browser.
- Added **Insert file** to the editor toolbar. It opens a searchable picker of
  files already stored on the account; images and videos are inserted as media
  blocks, other files as links.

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
- The static interface preview now has a warm/cool/grayscale switcher in its
  top bar and a palette section that renders the same workspace fragment in
  light and dark for all three palettes.
- Added an illustrated user guide covering workspace basics, the JOTXT Web Clipper, API automation, and iOS Shortcuts quick capture. It is available as a localized page on the project site in all five languages and as Markdown in English and Simplified Chinese, linked from the README and navigation.
- Published JOTXT Web Clipper on the Chrome Web Store and linked the store listing from the README, usage guides, project site, deployment notes, and extension docs.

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
