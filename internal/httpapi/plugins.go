package httpapi

import (
	"errors"
	"mime"
	"net/http"
	"path/filepath"
	"strings"

	"jotxt/internal/pluginhost"
)

type pluginView struct {
	pluginhost.Plugin
	BaseURL   string   `json:"baseUrl"`
	MainURL   string   `json:"mainUrl,omitempty"`
	StyleURLs []string `json:"styleUrls,omitempty"`
}

func pluginViewFor(plugin pluginhost.Plugin, enabled bool) pluginView {
	base := "/plugins/" + plugin.ID + "/"
	view := pluginView{Plugin: plugin, BaseURL: base}
	view.Enabled = enabled
	if plugin.Main != "" && plugin.Error == "" {
		view.MainURL = base + plugin.Main
	}
	for _, style := range plugin.Styles {
		view.StyleURLs = append(view.StyleURLs, base+style)
	}
	return view
}

func (a *API) listPlugins(w http.ResponseWriter, r *http.Request) {
	plugins, err := a.Plugins.List()
	if err != nil {
		a.internal(w, err)
		return
	}
	disabled := a.Store.DisabledPlugins()
	out := make([]pluginView, 0, len(plugins))
	for _, plugin := range plugins {
		if plugin.Error != "" || disabled[plugin.ID] {
			continue
		}
		out = append(out, pluginViewFor(plugin, true))
	}
	a.json(w, http.StatusOK, map[string]any{"plugins": out})
}

func (a *API) adminListPlugins(w http.ResponseWriter, r *http.Request) {
	if a.requireAdmin(w, r) == nil {
		return
	}
	plugins, err := a.Plugins.List()
	if err != nil {
		a.internal(w, err)
		return
	}
	disabled := a.Store.DisabledPlugins()
	out := make([]pluginView, 0, len(plugins))
	for _, plugin := range plugins {
		out = append(out, pluginViewFor(plugin, plugin.Error == "" && !disabled[plugin.ID]))
	}
	a.json(w, http.StatusOK, map[string]any{
		"plugins": out,
		"dir":     a.Plugins.Root,
	})
}

type adminPluginPatch struct {
	Enabled *bool `json:"enabled"`
}

func (a *API) adminSetPlugin(w http.ResponseWriter, r *http.Request) {
	actor := a.requireAdmin(w, r)
	if actor == nil {
		return
	}
	var req adminPluginPatch
	if !a.decode(w, r, &req) {
		return
	}
	if req.Enabled == nil {
		a.fail(w, http.StatusBadRequest, "enabled is required")
		return
	}
	id := r.PathValue("id")
	plugin, err := a.Plugins.Get(id)
	if err != nil {
		if errors.Is(err, pluginhost.ErrNotFound) {
			a.fail(w, http.StatusNotFound, "plugin not found")
			return
		}
		a.fail(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := a.Store.SetPluginEnabled(id, *req.Enabled); err != nil {
		a.internal(w, err)
		return
	}
	action := "admin.plugin.disable"
	if *req.Enabled {
		action = "admin.plugin.enable"
	}
	a.audit(r, actor, action, id, plugin.Version)
	a.json(w, http.StatusOK, map[string]any{
		"plugin": pluginViewFor(plugin, *req.Enabled),
	})
}

func (a *API) pluginAsset(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if a.Store.DisabledPlugins()[id] {
		http.NotFound(w, r)
		return
	}
	full, err := a.Plugins.Asset(id, r.PathValue("path"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	switch strings.ToLower(filepath.Ext(full)) {
	case ".js", ".mjs":
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	case ".css":
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	case ".json":
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
	case ".svg":
		w.Header().Set("Content-Type", "image/svg+xml")
	case ".png":
		w.Header().Set("Content-Type", "image/png")
	case ".jpg", ".jpeg":
		w.Header().Set("Content-Type", "image/jpeg")
	case ".webp":
		w.Header().Set("Content-Type", "image/webp")
	case ".woff2":
		w.Header().Set("Content-Type", "font/woff2")
	default:
		if value := mime.TypeByExtension(filepath.Ext(full)); value != "" {
			w.Header().Set("Content-Type", value)
		}
	}
	// Plugins are edited in place under the data directory; avoid sticky
	// browser caches so a container restart is enough to pick up changes.
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, full)
}
