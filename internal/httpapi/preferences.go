package httpapi

import (
	"net/http"

	"jotxt/internal/store"
)

func (a *API) getPreferences(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	prefs, configured, err := a.Store.GetPreferences(u.ID)
	if err != nil {
		a.internal(w, err)
		return
	}
	a.json(w, http.StatusOK, map[string]any{
		"preferences": prefs,
		"configured":  configured,
	})
}

func (a *API) savePreferences(w http.ResponseWriter, r *http.Request) {
	var prefs store.Preferences
	if !a.decode(w, r, &prefs) {
		return
	}
	u := userFrom(r)
	prefs, err := a.Store.SavePreferences(u.ID, prefs)
	if err != nil {
		a.internal(w, err)
		return
	}
	// Other tabs and devices receive the new palette, language, layout, and
	// motion settings immediately; the originating client already applied them.
	a.notify(r, u.ID, map[string]any{
		"type":        "preferences",
		"preferences": prefs,
	})
	a.json(w, http.StatusOK, map[string]any{
		"preferences": prefs,
		"configured":  true,
	})
}
