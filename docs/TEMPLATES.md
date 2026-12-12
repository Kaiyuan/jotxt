# Templates

JOTXT ships with sixteen built-in templates and lets each user keep a private
library of their own. Templates are normal pages marked as templates, so they
use the same block editor and can be changed at any time.

## Creating templates

- **From an existing page:** open the page menu in the top bar and choose
  **Save as template**. The page moves out of the normal page list and into
  **Templates**.
- **From the gallery:** open **Templates** and choose **New template**. The new
  template opens in the editor immediately.
- **Back to a page:** open a template you own and choose **Remove from
  templates** in the page menu. It returns to the page list.

Every new-note entry point opens the picker, where templates are searchable and
filterable by tag. Creating a note from a template copies its title, icon,
cover, tags, and blocks; later edits to either copy do not affect the other.

## Ownership and visibility

- Built-in templates have no owner and are visible to every user. They are
  read-only through the API.
- User templates belong to their creator and are private. Other users do not
  see them in the gallery, cannot create a page from them, and cannot export or
  delete them.
- Templates are never public notes. Marking a page as a template clears its
  public state and slug.

## Exporting

Templates you own can be exported from two places:

- the page menu: **Export template**
- the template gallery: the **Export** action on your own card

The download is a self-contained `.jotxt-template.json` document:

```json
{
  "format": "jotxt.template",
  "version": 1,
  "exportedAt": "2026-12-12T04:35:51.193554717Z",
  "appVersion": "0.0.1",
  "template": {
    "title": "Weekly review",
    "icon": "📝",
    "cover": "/assets/covers/cover-sand.svg",
    "tags": ["personal", "review"],
    "blocks": [
      {
        "type": "heading2",
        "text": "What moved",
        "checked": false
      },
      {
        "type": "todo",
        "text": "Pick next week's focus",
        "checked": false
      }
    ]
  }
}
```

The document contains no server ids, owner ids, or timestamps that belong to the
exporting installation, so it is safe to move between deployments.

## Importing

1. Open **Templates**.
2. Choose **Import** and select a `.jotxt-template.json` file.
3. The template is added to your private library and appears immediately.

Imports are validated before anything is stored:

- `format` must be `jotxt.template` and `version` must be `1`.
- Files are limited to 8 MB.
- At most 2,000 blocks; each block text is limited to 200,000 characters and
  properties are capped at 256 KB.
- Only known block types are accepted: `text`, `heading1`, `heading2`,
  `heading3`, `bullet`, `numbered`, `todo`, `quote`, `callout`, `code`,
  `divider`, `webclip`, `image`, `video`, and `table`.
- Image and video sources must be this server's `/media/` or `/assets/` paths,
  or a plain http(s) URL. Invalid sources degrade to a text block.
- Cover paths use the same safe-cover check as pages.
- Web Clip HTML is sanitized again on import.
- Missing titles and icons receive safe defaults.

An imported template is always private to the importing user, even if it came
from a built-in or another account.

## Portability notes

- Covers are limited to server-managed `/assets/…` or `/media/…` paths, so
  bundled covers keep working in every JOTXT installation. Imported documents
  with other cover values fall back to no cover.
- Web Clip blocks keep their sanitized inline HTML. Remote images may still be
  requested from the original host when the note is viewed.
- Image and video blocks keep their URLs. Files copied into the exporting
  server's `/media/` folder are not embedded in the template document, so point
  them at shared assets or re-upload them after importing on another server.
- AI settings, API keys, folders, and page history are not part of a template.
