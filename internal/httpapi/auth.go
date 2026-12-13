package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"jotxt/internal/secure"
	"jotxt/internal/store"
	"jotxt/internal/version"
)

func (a *API) audit(r *http.Request, actor *store.User, action, target, detail string) {
	actorID, actorName := "", ""
	if actor != nil {
		actorID = actor.ID
		actorName = actor.Username
	}
	a.Store.Audit(actorID, actorName, action, target, detail, a.clientIP(r))
}

func (a *API) authStatus(w http.ResponseWriter, r *http.Request) {
	site, err := a.Store.GetSiteSettings()
	if err != nil {
		a.internal(w, err)
		return
	}
	needsSetup, err := a.Store.NeedsSetup()
	if err != nil {
		a.internal(w, err)
		return
	}
	a.ensureCSRF(w, r)
	u := userFrom(r)
	resp := map[string]any{
		"needsSetup":    needsSetup,
		"authenticated": u != nil,
		"site": map[string]any{
			"siteName":            site.SiteName,
			"registrationEnabled": site.RegistrationEnabled,
			"inviteRequired":      site.InviteRequired,
			"publicPagesEnabled":  site.PublicPagesEnabled,
		},
	}
	if u != nil {
		resp["user"] = u
	}
	a.json(w, http.StatusOK, resp)
}

type setupRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	SiteName string `json:"siteName"`
}

func (a *API) setup(w http.ResponseWriter, r *http.Request) {
	if !a.checkSameOrigin(r) {
		a.fail(w, http.StatusForbidden, "Cross-origin request rejected")
		return
	}
	ip := a.clientIP(r)
	if ok, retry := a.setupLimiter.Allow("setup:" + ip); !ok {
		retryAfter(w, retry)
		a.fail(w, http.StatusTooManyRequests, "Please wait before trying setup again")
		return
	}
	needs, err := a.Store.NeedsSetup()
	if err != nil {
		a.internal(w, err)
		return
	}
	if !needs {
		a.fail(w, http.StatusForbidden, "Setup has already been completed")
		return
	}
	a.setupMu.Lock()
	defer a.setupMu.Unlock()
	needs, err = a.Store.NeedsSetup()
	if err != nil {
		a.internal(w, err)
		return
	}
	if !needs {
		a.fail(w, http.StatusForbidden, "Setup has already been completed")
		return
	}
	var req setupRequest
	if !a.decode(w, r, &req) {
		return
	}
	u, err := a.Store.CreateUser(req.Username, req.Email, req.Password, "admin", false)
	if err != nil {
		a.authError(w, err)
		return
	}
	if err := a.Store.AssignOrphanPages(u.ID); err != nil {
		a.internal(w, err)
		return
	}
	if strings.TrimSpace(req.SiteName) != "" {
		site, _ := a.Store.GetSiteSettings()
		site.SiteName = strings.TrimSpace(req.SiteName)
		_ = a.Store.SaveSiteSettings(site, nil, nil)
	}
	if err := a.issueSession(w, r, u); err != nil {
		a.internal(w, err)
		return
	}
	a.audit(r, u, "setup", u.ID, "initial administrator created")
	a.json(w, http.StatusCreated, map[string]any{"user": u})
}

type loginRequest struct {
	Login    string `json:"login"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	if !a.checkSameOrigin(r) {
		a.fail(w, http.StatusForbidden, "Cross-origin request rejected")
		return
	}
	ip := a.clientIP(r)
	if ok, retry := a.loginLimiter.Allow("login-ip:" + ip); !ok {
		retryAfter(w, retry)
		a.fail(w, http.StatusTooManyRequests, "Too many sign-in attempts. Please wait.")
		return
	}
	var req loginRequest
	if !a.decode(w, r, &req) {
		return
	}
	login := req.Login
	if login == "" {
		login = req.Username
	}
	if login == "" {
		login = req.Email
	}
	login = strings.TrimSpace(login)
	guardKey := ip + "|" + strings.ToLower(login)
	if ok, retry := a.loginGuard.Allowed(guardKey); !ok {
		retryAfter(w, retry)
		a.fail(w, http.StatusTooManyRequests, "This account is temporarily locked after repeated failures.")
		return
	}
	u, err := a.Store.Authenticate(login, req.Password)
	if err != nil {
		a.loginGuard.Fail(guardKey)
		a.audit(r, nil, "login.failed", login, "")
		a.fail(w, http.StatusUnauthorized, "Invalid username or password")
		return
	}
	a.loginGuard.Reset(guardKey)
	if err := a.issueSession(w, r, u); err != nil {
		a.internal(w, err)
		return
	}
	a.audit(r, u, "login", u.ID, "")
	a.json(w, http.StatusOK, map[string]any{"user": u})
}

type registerRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Invite   string `json:"invite"`
}

func (a *API) register(w http.ResponseWriter, r *http.Request) {
	if !a.checkSameOrigin(r) {
		a.fail(w, http.StatusForbidden, "Cross-origin request rejected")
		return
	}
	site, err := a.Store.GetSiteSettings()
	if err != nil {
		a.internal(w, err)
		return
	}
	ip := a.clientIP(r)
	if ok, retry := a.setupLimiter.Allow("register:" + ip); !ok {
		retryAfter(w, retry)
		a.fail(w, http.StatusTooManyRequests, "Too many registration attempts")
		return
	}
	var req registerRequest
	if !a.decode(w, r, &req) {
		return
	}
	role := "user"
	inviteCode := strings.TrimSpace(req.Invite)
	if !site.RegistrationEnabled && inviteCode == "" {
		a.fail(w, http.StatusForbidden, "Registration is disabled")
		return
	}
	if site.InviteRequired && inviteCode == "" {
		a.fail(w, http.StatusForbidden, "An invitation code is required")
		return
	}
	if inviteCode != "" {
		inv, err := a.Store.ValidateInvite(inviteCode, req.Email)
		if err != nil {
			a.fail(w, http.StatusForbidden, "The invitation code is invalid or expired")
			return
		}
		role = inv.Role
	}
	u, err := a.Store.CreateUser(req.Username, req.Email, req.Password, role, true)
	if err != nil {
		a.authError(w, err)
		return
	}
	if inviteCode != "" {
		if err := a.Store.ConsumeInvite(inviteCode, req.Email, u.ID); err != nil {
			_ = a.Store.DeleteUser(u.ID)
			a.fail(w, http.StatusForbidden, "The invitation code is no longer valid")
			return
		}
	}
	if err := a.issueSession(w, r, u); err != nil {
		a.internal(w, err)
		return
	}
	a.audit(r, u, "register", u.ID, "")
	a.json(w, http.StatusCreated, map[string]any{"user": u})
}

func (a *API) logout(w http.ResponseWriter, r *http.Request) {
	if !a.checkSameOrigin(r) {
		a.fail(w, http.StatusForbidden, "Cross-origin request rejected")
		return
	}
	if id := identityFrom(r); id != nil {
		a.Store.DeleteSession(id.SessionToken)
		a.audit(r, id.User, "logout", id.User.ID, "")
	}
	a.clearSessionCookies(w, r)
	a.json(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *API) me(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	usage, _ := a.Store.AIUsage(u.ID)
	prefs, prefsConfigured, err := a.Store.GetPreferences(u.ID)
	if err != nil {
		a.internal(w, err)
		return
	}
	a.json(w, http.StatusOK, map[string]any{
		"user":                  u,
		"aiUsage":               usage,
		"preferences":           prefs,
		"preferencesConfigured": prefsConfigured,
		"isAdmin":               u.IsAdmin(),
		"version":               version.Version,
	})
}

type updateMeRequest struct {
	Email string `json:"email"`
}

func (a *API) updateMe(w http.ResponseWriter, r *http.Request) {
	var req updateMeRequest
	if !a.decode(w, r, &req) {
		return
	}
	u := userFrom(r)
	updated, err := a.Store.UpdateProfile(u.ID, req.Email)
	if err != nil {
		a.authError(w, err)
		return
	}
	a.audit(r, updated, "profile.update", updated.ID, "")
	a.json(w, http.StatusOK, map[string]any{"user": updated})
}

type passwordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

func (a *API) changePassword(w http.ResponseWriter, r *http.Request) {
	var req passwordRequest
	if !a.decode(w, r, &req) {
		return
	}
	u := userFrom(r)
	if _, err := a.Store.Authenticate(u.Username, req.CurrentPassword); err != nil {
		a.fail(w, http.StatusBadRequest, "Current password is incorrect")
		return
	}
	if err := a.Store.SetPassword(u.ID, req.NewPassword); err != nil {
		a.authError(w, err)
		return
	}
	if err := a.issueSession(w, r, u); err != nil {
		a.internal(w, err)
		return
	}
	a.audit(r, u, "password.change", u.ID, "")
	a.json(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *API) listAPIKeys(w http.ResponseWriter, r *http.Request) {
	keys, err := a.Store.ListAPIKeys(userFrom(r).ID)
	if err != nil {
		a.internal(w, err)
		return
	}
	a.json(w, http.StatusOK, map[string]any{"keys": keys})
}

type createAPIKeyRequest struct {
	Name string `json:"name"`
}

func (a *API) createAPIKey(w http.ResponseWriter, r *http.Request) {
	var req createAPIKeyRequest
	if !a.decode(w, r, &req) {
		return
	}
	key, err := a.Store.CreateAPIKey(userFrom(r).ID, req.Name)
	if err != nil {
		a.internal(w, err)
		return
	}
	a.audit(r, userFrom(r), "apikey.create", key.Key.ID, key.Key.Name)
	a.json(w, http.StatusCreated, key)
}

func (a *API) revokeAPIKey(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	if err := a.Store.RevokeAPIKey(u.ID, r.PathValue("id")); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			a.fail(w, http.StatusNotFound, "API key not found")
			return
		}
		a.internal(w, err)
		return
	}
	a.audit(r, u, "apikey.revoke", r.PathValue("id"), "")
	a.json(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *API) authError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, secure.ErrInvalidUsername):
		a.fail(w, http.StatusBadRequest, "Username must be 3-32 characters using a-z, 0-9, underscore or dash.")
	case errors.Is(err, secure.ErrInvalidEmail):
		a.fail(w, http.StatusBadRequest, "Enter a valid email address.")
	case errors.Is(err, secure.ErrInvalidPassword):
		a.fail(w, http.StatusBadRequest, "Password must be at least 10 characters and use three of: lowercase, uppercase, digit, symbol.")
	case errors.Is(err, store.ErrConflict):
		a.fail(w, http.StatusConflict, "That username or email is already in use.")
	case errors.Is(err, store.ErrForbidden):
		a.fail(w, http.StatusForbidden, err.Error())
	default:
		a.internal(w, err)
	}
}
