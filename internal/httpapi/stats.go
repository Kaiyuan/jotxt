package httpapi

import "net/http"

func (a *API) userStats(w http.ResponseWriter, r *http.Request) {
	stats, err := a.Store.StatsFor(userFrom(r).ID)
	if err != nil {
		a.internal(w, err)
		return
	}
	a.json(w, http.StatusOK, stats)
}
