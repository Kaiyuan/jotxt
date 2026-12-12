# Plugins

JOTXT plugins are small browser modules kept inside the data folder. The Go
server never executes plugin code. It validates a manifest, serves the plugin's
static files, and lets the signed-in browser load the module. This keeps the
single-binary deployment and works the same way in Docker and native builds.

> Plugins run with the same origin and permissions as the signed-in user. They
> can call the JOTXT API, read the current page, and change the interface. Only
> install plugins you trust. Administrators can disable a plugin at any time
> from **Admin → Plugins**.

## Where plugins live

The data directory contains a `plugins` folder:

```text
data/
  jotxt.db
  secret.key
  files/
  plugins/
    hello-world/
      plugin.json
      plugin.js
      plugin.css
```

With Docker Compose the host folder is `./data/plugins`, because `./data` is
mounted at `/data`:

```text
./data/plugins/hello-world/plugin.json
```

Create the folder, copy the plugin files, and refresh the browser. The server
rescans the directory on every request, so no restart is needed. If a plugin is
already loaded, refresh the page to pick up changed JavaScript.

## Manifest

`plugin.json` is required. The folder name must equal the manifest `id`.

```json
{
  "id": "hello-world",
  "name": "Hello world",
  "version": "1.0.0",
  "description": "Adds a greeting button and a palette command.",
  "author": "Your name",
  "homepage": "https://example.com/hello-world",
  "icon": "icon.svg",
  "main": "plugin.js",
  "styles": ["plugin.css"],
  "permissions": ["commands", "ui", "pages"]
}
```

| Field | Required | Notes |
| --- | --- | --- |
| `id` | Yes | Lowercase letters, numbers, dots, dashes, or underscores; 2–64 characters. Must match the folder name. |
| `name` | No | Display name. Defaults to the id. |
| `version` | No | Displayed in the admin panel and used to bust module caches. Defaults to `0.0.0`. |
| `description` | No | Short summary shown to administrators. |
| `author`, `homepage` | No | Attribution metadata. |
| `icon` | No | Relative image path inside the plugin folder. |
| `main` | No | Entry module, relative to the folder. Defaults to `plugin.js`. |
| `styles` | No | Relative CSS files injected into the page. |
| `permissions` | No | Informational labels such as `commands`, `ui`, `pages`, `templates`, `storage`. Documentation only; the browser grants the same API either way. |

Paths must stay inside the plugin folder. Absolute paths, `..`, hidden files,
missing entry files, and manifest/folder id mismatches make the plugin invalid;
the admin panel shows the reason and the plugin is not loaded.

## Entry module

`plugin.js` is an ES module with a default export:

```js
export default {
  setup(api) {
    api.commands.register({
      id: "greet",
      title: "Say hello",
      description: "Show a greeting from the hello-world plugin",
      icon: "zap",
      run() {
        api.toast("Hello from a plugin");
      },
    });

    api.slots.mount(
      "topbar",
      api.ui.button("Hello", () => api.toast("Hello from the top bar"))
    );
  },
};
```

`setup(api)` runs once after the workspace has loaded. It may return a promise;
rejections and thrown errors are logged and collected in `pluginState.errors`.

Plugins may also call `window.JOTXT.registerPlugin({ id, setup })` instead of
exporting a default object. `window.JOTXT.apiVersion` is `1`.

## API surface

```js
api.apiVersion                    // 1
api.id                            // plugin id
api.manifest                      // manifest sent by /api/plugins
api.user                          // current user snapshot
api.site                          // site flags snapshot
api.locale                        // active locale id
api.version                       // JOTXT version
api.t(key, fallback)              // plugin-local translation helper
api.toast(message, options)       // app toast
api.navigate(path)                // client-side navigation
api.request(path, options)        // authenticated /api request helper
api.style(css)                    // inject a <style> tag; returns a disposer
```

### Commands

```js
const dispose = api.commands.register({
  id: "unique-within-plugin",
  title: "Visible in the command palette",
  description: "Optional subtitle",
  icon: "zap",       // icon name from the app icon set, or "sparkles"
  keys: ["⌘", "J"],  // optional display-only shortcut
  run(context) {
    // context = { user, page, apiVersion }
  },
});
dispose(); // remove the command
```

The command id is namespaced as `<plugin-id>:<id>`. Commands appear in the
command palette under **Plugin commands**.

### Slots

```js
const dispose = api.slots.mount("topbar", node);
```

`node` is a DOM node, usually built with `api.ui.button(...)` or
`api.ui.element(...)`. The topbar slot is available today. If a slot is not
rendered yet, the plugin host waits for it with a `MutationObserver`; the
returned disposer removes the node.

`api.ui.button(label, onClick, options)` returns a styled button.
`api.ui.element(tag, props, children)` builds a DOM node. Supported props:
`className`, `text`, `html`, `style` (object), `dataset` (object), `on*`
functions, and normal attributes.

### Events

```js
const off = api.events.on("page-saved", ({ id, savedAt }) => {
  console.log("saved", id, savedAt);
});
off();
```

Events are delivered as `window` custom events named `jotxt:<name>`:

| Event | Detail |
| --- | --- |
| `route` | `{ to, from, name }` |
| `page-open` | `{ id, page }` |
| `page-saved` | `{ id, savedAt }` |

A plugin can also dispatch or listen with `window.addEventListener("jotxt:...")`.

### Pages and templates

```js
await api.pages.list();                       // current sidebar pages
await api.pages.get(pageId);                  // page and blocks
await api.pages.create({ title: "From plugin" });
await api.pages.saveBlocks(pageId, blocks);   // replace all blocks
await api.pages.appendBlock(pageId, block);

await api.templates.list();
await api.templates.export(templateId);       // portable JSON document
await api.templates.import(document);         // imports, then refreshes state
```

All calls use the current session and CSRF token. Plugin code cannot gain more
access than the signed-in user.

### Storage

```js
api.storage.set("lastValue", 42);
api.storage.get("lastValue", 0);
api.storage.remove("lastValue");
```

Keys are namespaced under `jotxt.plugin.<plugin-id>.` in `localStorage`.

## Enabling and disabling

Administrators see discovered plugins at **Admin → Plugins**, including
invalid manifests. Disabling a plugin hides it from `/api/plugins` and makes its
assets return 404 on the next page load. The plugin's files stay on disk.

## Example plugin

```text
data/plugins/hello-world/plugin.json
data/plugins/hello-world/plugin.js
```

```json
{
  "id": "hello-world",
  "name": "Hello world",
  "version": "1.0.0",
  "description": "A minimal JOTXT plugin.",
  "main": "plugin.js",
  "permissions": ["commands", "ui"]
}
```

```js
export default {
  setup(api) {
    api.commands.register({
      id: "hello",
      title: "Say hello",
      run: () => api.toast("Hello from JOTXT"),
    });
  },
};
```

Refresh the app. The command appears in the command palette, and the plugin is
listed in **Admin → Plugins**.

## Security model

- Plugin discovery only reads `plugin.json` and static files. No Go `plugin`
  package, dynamic library, or server-side code execution is involved.
- Asset paths are cleaned and resolved through symlinks, so a plugin cannot
  serve files outside its own folder.
- Plugins are served from the same origin because the browser must import their
  ES modules. The Content Security Policy allows same-origin scripts.
- Treat a plugin like any other script you would add to a website: review it
  before installing, keep it updated, and remove folders you no longer use.
