// Package pluginhost discovers browser-side plugins stored under the data
// directory. A plugin is a folder with a plugin.json manifest and optional
// JavaScript, CSS, and asset files. JOTXT never executes plugin code on the
// server; the manifest is served to the browser, which loads the module.
package pluginhost

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const manifestName = "plugin.json"

var pluginIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{1,63}$`)

var (
	ErrNotFound = errors.New("plugin not found")
	ErrInvalid  = errors.New("invalid plugin")
)

// Plugin is a discovered plugin together with its administrator state.
type Plugin struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Description string   `json:"description,omitempty"`
	Author      string   `json:"author,omitempty"`
	Homepage    string   `json:"homepage,omitempty"`
	Icon        string   `json:"icon,omitempty"`
	Main        string   `json:"main,omitempty"`
	Styles      []string `json:"styles,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
	Enabled     bool     `json:"enabled"`
	Error       string   `json:"error,omitempty"`
	Dir         string   `json:"-"`
}

// Host owns the plugins directory and rescans it on demand, so dropping a
// folder into a running container is enough to make it visible.
type Host struct {
	Root string
}

func New(root string) *Host {
	return &Host{Root: root}
}

// List returns every valid plugin directory. Invalid directories are returned
// with Error set so the administrator can see why a plugin did not load.
func (h *Host) List() ([]Plugin, error) {
	if h == nil || h.Root == "" {
		return []Plugin{}, nil
	}
	entries, err := os.ReadDir(h.Root)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return []Plugin{}, nil
		}
		return nil, err
	}
	plugins := []Plugin{}
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		plugin := h.read(entry.Name())
		plugins = append(plugins, plugin)
	}
	sort.Slice(plugins, func(i, j int) bool {
		if plugins[i].Name == plugins[j].Name {
			return plugins[i].ID < plugins[j].ID
		}
		return strings.ToLower(plugins[i].Name) < strings.ToLower(plugins[j].Name)
	})
	return plugins, nil
}

func (h *Host) Get(id string) (Plugin, error) {
	if h == nil || h.Root == "" || !pluginIDPattern.MatchString(id) {
		return Plugin{}, ErrNotFound
	}
	info, err := os.Stat(filepath.Join(h.Root, id))
	if err != nil || !info.IsDir() {
		return Plugin{}, ErrNotFound
	}
	plugin := h.read(id)
	if plugin.Error != "" {
		return plugin, fmt.Errorf("%w: %s", ErrInvalid, plugin.Error)
	}
	return plugin, nil
}

func (h *Host) read(id string) Plugin {
	dir := filepath.Join(h.Root, id)
	plugin := Plugin{ID: id, Name: id, Dir: dir}
	raw, err := os.ReadFile(filepath.Join(dir, manifestName))
	if err != nil {
		plugin.Error = "plugin.json is missing or unreadable"
		return plugin
	}
	var manifest struct {
		ID          string   `json:"id"`
		Name        string   `json:"name"`
		Version     string   `json:"version"`
		Description string   `json:"description"`
		Author      string   `json:"author"`
		Homepage    string   `json:"homepage"`
		Icon        string   `json:"icon"`
		Main        string   `json:"main"`
		Styles      []string `json:"styles"`
		Permissions []string `json:"permissions"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		plugin.Error = "plugin.json is not valid JSON"
		return plugin
	}
	if manifest.ID != id {
		plugin.Error = fmt.Sprintf("manifest id %q does not match folder name %q", manifest.ID, id)
		return plugin
	}
	if !pluginIDPattern.MatchString(manifest.ID) {
		plugin.Error = "manifest id must use lowercase letters, numbers, dots, dashes, or underscores"
		return plugin
	}
	plugin.Name = strings.TrimSpace(manifest.Name)
	if plugin.Name == "" {
		plugin.Name = id
	}
	plugin.Version = strings.TrimSpace(manifest.Version)
	if plugin.Version == "" {
		plugin.Version = "0.0.0"
	}
	plugin.Description = strings.TrimSpace(manifest.Description)
	plugin.Author = strings.TrimSpace(manifest.Author)
	plugin.Homepage = strings.TrimSpace(manifest.Homepage)
	plugin.Icon = strings.TrimSpace(manifest.Icon)
	plugin.Permissions = cleanList(manifest.Permissions)
	plugin.Styles = cleanList(manifest.Styles)

	main := strings.TrimSpace(manifest.Main)
	if main == "" {
		main = "plugin.js"
	}
	main, err = cleanAssetPath(main)
	if err != nil {
		plugin.Error = "main must be a relative file inside the plugin folder"
		return plugin
	}
	plugin.Main = main
	if !fileExists(filepath.Join(dir, filepath.FromSlash(main))) {
		plugin.Error = fmt.Sprintf("entry file %q does not exist", main)
		return plugin
	}
	for _, style := range plugin.Styles {
		if _, err := cleanAssetPath(style); err != nil {
			plugin.Error = "styles must be relative files inside the plugin folder"
			return plugin
		}
		if !fileExists(filepath.Join(dir, filepath.FromSlash(style))) {
			plugin.Error = fmt.Sprintf("style file %q does not exist", style)
			return plugin
		}
	}
	if plugin.Icon != "" {
		icon, err := cleanAssetPath(plugin.Icon)
		if err != nil {
			plugin.Error = "icon must be a relative file inside the plugin folder"
			return plugin
		}
		if !fileExists(filepath.Join(dir, filepath.FromSlash(icon))) {
			plugin.Error = fmt.Sprintf("icon file %q does not exist", icon)
			return plugin
		}
		plugin.Icon = icon
	}
	return plugin
}

func cleanList(values []string) []string {
	out := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}

func fileExists(name string) bool {
	info, err := os.Stat(name)
	return err == nil && info.Mode().IsRegular()
}

// cleanAssetPath normalizes a relative path and rejects traversal, absolute
// paths, and hidden files.
func cleanAssetPath(name string) (string, error) {
	name = strings.TrimSpace(strings.ReplaceAll(name, "\\", "/"))
	if name == "" || strings.HasPrefix(name, "/") {
		return "", ErrInvalid
	}
	cleaned := filepath.ToSlash(filepath.Clean(name))
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.Contains(cleaned, "/../") {
		return "", ErrInvalid
	}
	for _, part := range strings.Split(cleaned, "/") {
		if part == "" || strings.HasPrefix(part, ".") {
			return "", ErrInvalid
		}
	}
	return cleaned, nil
}

// Asset resolves a request path inside an enabled plugin directory. The
// returned path is guaranteed to stay within the plugin folder, even through
// symlinks.
func (h *Host) Asset(id, name string) (string, error) {
	plugin, err := h.Get(id)
	if err != nil {
		return "", err
	}
	rel, err := cleanAssetPath(name)
	if err != nil {
		return "", err
	}
	root, err := filepath.EvalSymlinks(plugin.Dir)
	if err != nil {
		return "", ErrNotFound
	}
	full, err := filepath.EvalSymlinks(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return "", ErrNotFound
	}
	inside, err := filepath.Rel(root, full)
	if err != nil || inside == ".." || strings.HasPrefix(inside, ".."+string(os.PathSeparator)) {
		return "", ErrNotFound
	}
	info, err := os.Stat(full)
	if err != nil || !info.Mode().IsRegular() {
		return "", ErrNotFound
	}
	return full, nil
}
