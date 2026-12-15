package httpapi

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"jotxt/internal/pluginhost"
	"jotxt/internal/ratelimit"
	"jotxt/internal/secure"
	"jotxt/internal/store"
	"jotxt/internal/version"
)

const (
	sessionCookie = "jotxt_session"
	csrfCookie    = "jotxt_csrf"
	sessionTTL    = 30 * 24 * time.Hour
)

type API struct {
	Store          *store.Store
	Web            fs.FS
	Log            *log.Logger
	DataDir        string
	FilesDir       string
	Plugins        *pluginhost.Host
	TrustProxy     bool
	AllowPrivateAI bool

	publicTemplate *template.Template

	loginLimiter *ratelimit.Limiter
	setupLimiter *ratelimit.Limiter
	apiLimiter   *ratelimit.Limiter
	extLimiter   *ratelimit.Limiter
	loginGuard   *ratelimit.LoginGuard
	setupMu      sync.Mutex
	hub          *eventHub
}

type authIdentity struct {
	User         *store.User
	Kind         string // session or api_key
	SessionToken string
}

type identityKey struct{}

func identityFrom(r *http.Request) *authIdentity {
	v, _ := r.Context().Value(identityKey{}).(*authIdentity)
	return v
}

func userFrom(r *http.Request) *store.User {
	if id := identityFrom(r); id != nil {
		return id.User
	}
	return nil
}

func adminFrom(r *http.Request) *store.User {
	u := userFrom(r)
	if u != nil && u.IsAdmin() {
		return u
	}
	return nil
}

func New(st *store.Store, web fs.FS, logger *log.Logger, dataDir, filesDir string, trustProxy bool) (*API, error) {
	tpl, err := template.ParseFS(web, "public.html")
	if err != nil {
		return nil, fmt.Errorf("parse public template: %w", err)
	}
	pluginsDir := filepath.Join(dataDir, "plugins")
	if err := os.MkdirAll(pluginsDir, 0o750); err != nil {
		return nil, fmt.Errorf("create plugins directory: %w", err)
	}
	return &API{
		Store:          st,
		Web:            web,
		Log:            logger,
		DataDir:        dataDir,
		FilesDir:       filesDir,
		Plugins:        pluginhost.New(pluginsDir),
		TrustProxy:     trustProxy,
		publicTemplate: tpl,
		loginLimiter:   ratelimit.New(20, 20),
		setupLimiter:   ratelimit.New(5, 5),
		apiLimiter:     ratelimit.New(600, 120),
		extLimiter:     ratelimit.New(120, 40),
		loginGuard:     ratelimit.NewLoginGuard(),
		hub:            newEventHub(),
	}, nil
}

func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", a.health)
	mux.HandleFunc("GET /api/auth/status", a.authStatus)
	mux.HandleFunc("POST /api/setup", a.setup)
	mux.HandleFunc("POST /api/auth/login", a.login)
	mux.HandleFunc("POST /api/auth/register", a.register)
	mux.HandleFunc("POST /api/auth/logout", a.logout)
	mux.HandleFunc("GET /api/me", a.me)
	mux.HandleFunc("PATCH /api/me", a.updateMe)
	mux.HandleFunc("POST /api/me/password", a.changePassword)
	mux.HandleFunc("GET /api/me/export", a.exportAccountNotes)
	mux.HandleFunc("POST /api/me/import", a.importAccountNotes)
	mux.HandleFunc("GET /api/me/preferences", a.getPreferences)
	mux.HandleFunc("PUT /api/me/preferences", a.savePreferences)
	mux.HandleFunc("GET /api/me/stats", a.userStats)
	mux.HandleFunc("GET /api/me/files", a.listUserFiles)
	mux.HandleFunc("POST /api/me/files/cleanup", a.cleanupUnusedFiles)
	mux.HandleFunc("GET /api/me/api-keys", a.listAPIKeys)
	mux.HandleFunc("POST /api/me/api-keys", a.createAPIKey)
	mux.HandleFunc("DELETE /api/me/api-keys/{id}", a.revokeAPIKey)
	mux.HandleFunc("GET /api/me/ai", a.getAIConfig)
	mux.HandleFunc("PUT /api/me/ai", a.saveAIConfig)
	mux.HandleFunc("POST /api/me/ai/test", a.testAI)
	mux.HandleFunc("POST /api/uploads", a.upload)
	mux.HandleFunc("POST /api/attachments", a.attachmentUpload)

	mux.HandleFunc("GET /api/bootstrap", a.bootstrap)
	mux.HandleFunc("GET /api/events", a.events)
	mux.HandleFunc("GET /api/pages", a.listPages)
	mux.HandleFunc("POST /api/pages", a.createPage)
	mux.HandleFunc("GET /api/folders", a.listFolders)
	mux.HandleFunc("POST /api/folders", a.createFolder)
	mux.HandleFunc("PATCH /api/folders/{id}", a.renameFolder)
	mux.HandleFunc("DELETE /api/folders/{id}", a.deleteFolder)
	mux.HandleFunc("GET /api/pages/{id}", a.getPage)
	mux.HandleFunc("PATCH /api/pages/{id}", a.patchPage)
	mux.HandleFunc("DELETE /api/pages/{id}", a.trashPage)
	mux.HandleFunc("DELETE /api/pages/{id}/permanent", a.deletePage)
	mux.HandleFunc("POST /api/pages/{id}/restore", a.restorePage)
	mux.HandleFunc("POST /api/pages/{id}/duplicate", a.duplicatePage)
	mux.HandleFunc("PUT /api/pages/{id}/blocks", a.saveBlocks)
	mux.HandleFunc("POST /api/pages/{id}/blocks", a.appendBlock)
	mux.HandleFunc("GET /api/pages/{id}/export", a.exportMarkdown)
	mux.HandleFunc("GET /api/templates", a.listTemplates)
	mux.HandleFunc("POST /api/templates/import", a.importTemplate)
	mux.HandleFunc("GET /api/templates/{id}/export", a.exportTemplate)
	mux.HandleFunc("DELETE /api/templates/{id}", a.deleteTemplate)
	mux.HandleFunc("GET /api/search", a.search)

	mux.HandleFunc("GET /api/plugins", a.listPlugins)

	mux.HandleFunc("GET /api/ai/presets", a.aiPresets)
	mux.HandleFunc("POST /api/ai/chat", a.aiChat)

	mux.HandleFunc("GET /api/admin/overview", a.adminOverview)
	mux.HandleFunc("GET /api/admin/users", a.adminListUsers)
	mux.HandleFunc("POST /api/admin/users", a.adminCreateUser)
	mux.HandleFunc("PATCH /api/admin/users/{id}", a.adminPatchUser)
	mux.HandleFunc("POST /api/admin/users/{id}/password", a.adminSetPassword)
	mux.HandleFunc("DELETE /api/admin/users/{id}", a.adminDeleteUser)
	mux.HandleFunc("GET /api/admin/invites", a.adminListInvites)
	mux.HandleFunc("POST /api/admin/invites", a.adminCreateInvite)
	mux.HandleFunc("DELETE /api/admin/invites/{id}", a.adminDeleteInvite)
	mux.HandleFunc("GET /api/admin/settings", a.adminGetSettings)
	mux.HandleFunc("PUT /api/admin/settings", a.adminSaveSettings)
	mux.HandleFunc("POST /api/admin/settings/test-email", a.adminTestEmail)
	mux.HandleFunc("GET /api/admin/backup", a.adminBackup)
	mux.HandleFunc("POST /api/admin/purge-trash", a.adminPurgeTrash)
	mux.HandleFunc("GET /api/admin/pages", a.adminListPages)
	mux.HandleFunc("DELETE /api/admin/pages/{id}", a.adminDeletePage)
	mux.HandleFunc("GET /api/admin/audit", a.adminAudit)
	mux.HandleFunc("GET /api/admin/plugins", a.adminListPlugins)
	mux.HandleFunc("PATCH /api/admin/plugins/{id}", a.adminSetPlugin)

	mux.HandleFunc("GET /api/public/{username}", a.publicProfileAPI)
	mux.HandleFunc("GET /api/public/{username}/{slug}", a.publicNoteAPI)

	mux.HandleFunc("GET /api/extension/v1/me", a.extensionMe)
	mux.HandleFunc("GET /api/extension/v1/folders", a.extensionFolders)
	mux.HandleFunc("POST /api/extension/v1/capture", a.extensionCapture)
	mux.HandleFunc("POST /api/extension/v1/media", a.extensionMedia)
	mux.HandleFunc("OPTIONS /api/extension/{rest...}", a.extensionPreflight)

	mux.HandleFunc("GET /login", a.serveAuth)
	mux.HandleFunc("GET /setup", a.serveAuth)
	mux.HandleFunc("GET /u/{username}", a.publicProfile)
	mux.HandleFunc("GET /u/{username}/{slug}", a.publicNote)
	mux.HandleFunc("GET /plugins/{id}/{path...}", a.pluginAsset)
	mux.Handle("GET /media/", a.media())
	mux.Handle("/", a.static())
	return a.middleware(mux)
}

func (a *API) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		w.Header().Set("X-Permitted-Cross-Domain-Policies", "none")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
		}
		if a.isSecure(r) {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; img-src 'self' data: blob: https: http:; style-src 'self' 'unsafe-inline'; "+
				"script-src 'self' 'sha256-OY4O1DpNeSBwlgOlRqqZqEmZVXdEUI18zd/VBoP+lPY=' 'unsafe-eval'; font-src 'self'; connect-src 'self'; "+
				"media-src 'self' https: http:; object-src 'none'; base-uri 'self'; form-action 'self'")

		if strings.HasPrefix(r.URL.Path, "/api/extension/") {
			a.setCORS(w)
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}

		ident := a.resolveIdentity(r)
		if ident != nil {
			r = r.WithContext(context.WithValue(r.Context(), identityKey{}, ident))
		}

		p := r.URL.Path
		if len(p) > 1 && strings.HasSuffix(p, "/") {
			target := strings.TrimRight(p, "/")
			if r.URL.RawQuery != "" {
				target += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, target, http.StatusMovedPermanently)
			return
		}
		if isPublicPath(p) {
			if (p == "/login" || p == "/setup") && ident != nil {
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}
			next.ServeHTTP(w, r)
			return
		}

		if strings.HasPrefix(p, "/api/extension/") {
			if ident == nil {
				a.fail(w, http.StatusUnauthorized, "API key required")
				return
			}
			key := "ext:" + ident.User.ID + ":" + a.clientIP(r)
			if ok, retry := a.extLimiter.Allow(key); !ok {
				retryAfter(w, retry)
				a.fail(w, http.StatusTooManyRequests, "Too many capture requests")
				return
			}
			next.ServeHTTP(w, r)
			return
		}

		if ident == nil {
			if strings.HasPrefix(p, "/api/") {
				a.fail(w, http.StatusUnauthorized, "Authentication required")
				return
			}
			target := "/login"
			if p != "/" {
				target += "?next=" + url.QueryEscape(p)
			}
			http.Redirect(w, r, target, http.StatusSeeOther)
			return
		}

		if ident.Kind == "api_key" && !strings.HasPrefix(p, "/api/") {
			a.fail(w, http.StatusForbidden, "API keys are limited to the extension API")
			return
		}
		if ident.Kind == "api_key" && !strings.HasPrefix(p, "/api/extension/") {
			a.fail(w, http.StatusForbidden, "API keys are limited to the extension API")
			return
		}

		if strings.HasPrefix(p, "/api/") && r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
			if !a.checkSameOrigin(r) {
				a.fail(w, http.StatusForbidden, "Cross-origin request rejected")
				return
			}
			if ident.Kind == "session" && !isAuthMutation(p) {
				if !a.checkCSRF(r) {
					a.fail(w, http.StatusForbidden, "Invalid CSRF token")
					return
				}
			}
		}

		if strings.HasPrefix(p, "/api/") {
			key := ident.User.ID + ":" + a.clientIP(r)
			if ok, retry := a.apiLimiter.Allow(key); !ok {
				retryAfter(w, retry)
				a.fail(w, http.StatusTooManyRequests, "Too many requests")
				return
			}
		}

		if a.Log != nil {
			defer func() {
				a.Log.Printf("%s %s %s (%s)", r.Method, r.URL.Path, ident.User.Username, time.Since(start).Round(time.Millisecond))
			}()
		}
		next.ServeHTTP(w, r)
	})
}

func isPublicPath(p string) bool {
	if p == "/login" || p == "/setup" {
		return true
	}
	if strings.HasPrefix(p, "/api/auth/") || strings.HasPrefix(p, "/api/public/") || p == "/api/health" || p == "/api/setup" {
		return true
	}
	if strings.HasPrefix(p, "/u/") {
		return true
	}
	for _, prefix := range []string{"/assets/", "/vendor/", "/css/", "/js/", "/media/"} {
		if strings.HasPrefix(p, prefix) {
			return true
		}
	}
	switch p {
	case "/favicon.ico", "/manifest.webmanifest", "/robots.txt", "/sw.js", "/offline.html":
		return true
	}
	return false
}

func isAuthMutation(p string) bool {
	switch p {
	case "/api/setup", "/api/auth/login", "/api/auth/register", "/api/auth/logout":
		return true
	}
	return false
}

func (a *API) resolveIdentity(r *http.Request) *authIdentity {
	if c, err := r.Cookie(sessionCookie); err == nil && c.Value != "" {
		if u, err := a.Store.UserBySession(c.Value); err == nil {
			return &authIdentity{User: u, Kind: "session", SessionToken: c.Value}
		}
	}
	secret := ""
	if h := r.Header.Get("Authorization"); strings.HasPrefix(strings.ToLower(h), "bearer ") {
		secret = strings.TrimSpace(h[7:])
	}
	if secret == "" {
		secret = strings.TrimSpace(r.Header.Get("X-API-Key"))
	}
	if secret != "" {
		if u, err := a.Store.UserByAPIKey(secret); err == nil {
			return &authIdentity{User: u, Kind: "api_key"}
		}
	}
	return nil
}

func (a *API) checkSameOrigin(r *http.Request) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	return strings.EqualFold(u.Host, r.Host)
}

func (a *API) checkCSRF(r *http.Request) bool {
	c, err := r.Cookie(csrfCookie)
	if err != nil || c.Value == "" {
		return false
	}
	header := strings.TrimSpace(r.Header.Get("X-CSRF-Token"))
	if header == "" {
		header = strings.TrimSpace(r.Header.Get("X-CSRFToken"))
	}
	return subtle.ConstantTimeCompare([]byte(c.Value), []byte(header)) == 1
}

func (a *API) ensureCSRF(w http.ResponseWriter, r *http.Request) string {
	if c, err := r.Cookie(csrfCookie); err == nil && len(c.Value) >= 20 {
		return c.Value
	}
	token, _ := secure.RandomToken(24)
	http.SetCookie(w, &http.Cookie{
		Name:     csrfCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   int(sessionTTL.Seconds()),
		SameSite: http.SameSiteLaxMode,
		Secure:   a.isSecure(r),
	})
	return token
}

func (a *API) issueSession(w http.ResponseWriter, r *http.Request, u *store.User) error {
	token, err := a.Store.CreateSession(u.ID, a.clientIP(r), r.UserAgent(), sessionTTL)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		MaxAge:   int(sessionTTL.Seconds()),
		SameSite: http.SameSiteLaxMode,
		Secure:   a.isSecure(r),
	})
	csrf, _ := secure.RandomToken(24)
	http.SetCookie(w, &http.Cookie{
		Name:     csrfCookie,
		Value:    csrf,
		Path:     "/",
		MaxAge:   int(sessionTTL.Seconds()),
		SameSite: http.SameSiteLaxMode,
		Secure:   a.isSecure(r),
	})
	return nil
}

func (a *API) clearSessionCookies(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: a.isSecure(r)})
	http.SetCookie(w, &http.Cookie{Name: csrfCookie, Value: "", Path: "/", MaxAge: -1, SameSite: http.SameSiteLaxMode, Secure: a.isSecure(r)})
}

func (a *API) isSecure(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	return a.TrustProxy && strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

func (a *API) clientIP(r *http.Request) string {
	if a.TrustProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			if ip := strings.TrimSpace(parts[0]); ip != "" {
				return ip
			}
		}
		if ip := strings.TrimSpace(r.Header.Get("X-Real-IP")); ip != "" {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (a *API) setCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-API-Key")
	w.Header().Set("Access-Control-Max-Age", "86400")
	w.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
}

func retryAfter(w http.ResponseWriter, d time.Duration) {
	secs := int(d.Seconds())
	if secs < 1 {
		secs = 1
	}
	w.Header().Set("Retry-After", fmt.Sprintf("%d", secs))
}

func (a *API) json(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		if a.Log != nil {
			a.Log.Printf("encode response: %v", err)
		}
	}
}

func (a *API) fail(w http.ResponseWriter, status int, msg string) {
	a.json(w, status, map[string]any{"error": msg})
}

func (a *API) decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if r.Body == nil {
		a.fail(w, http.StatusBadRequest, "missing request body")
		return false
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20))
	if err := dec.Decode(v); err != nil {
		a.fail(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return false
	}
	return true
}

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	a.json(w, http.StatusOK, map[string]any{"ok": true, "time": time.Now().UTC(), "version": version.Version})
}

func (a *API) requireAdmin(w http.ResponseWriter, r *http.Request) *store.User {
	u := adminFrom(r)
	if u == nil {
		a.fail(w, http.StatusForbidden, "Administrator access required")
		return nil
	}
	return u
}

func (a *API) static() http.Handler {
	fileServer := http.FileServer(http.FS(a.Web))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clean := path.Clean("/" + r.URL.Path)
		if clean == "/" {
			a.serveIndex(w, r)
			return
		}
		name := strings.TrimPrefix(clean, "/")
		if info, err := fs.Stat(a.Web, name); err == nil && !info.IsDir() {
			if clean == "/sw.js" {
				w.Header().Set("Cache-Control", "no-cache")
			} else if clean == "/manifest.webmanifest" || clean == "/offline.html" {
				w.Header().Set("Cache-Control", "no-cache")
			} else if strings.HasPrefix(clean, "/assets/") || strings.HasPrefix(clean, "/vendor/") {
				w.Header().Set("Cache-Control", "public, max-age=604800")
			}
			fileServer.ServeHTTP(w, r)
			return
		}
		if path.Ext(clean) != "" {
			http.NotFound(w, r)
			return
		}
		a.serveIndex(w, r)
	})
}

func (a *API) serveIndex(w http.ResponseWriter, r *http.Request) {
	a.ensureCSRF(w, r)
	b, err := fs.ReadFile(a.Web, "index.html")
	if err != nil {
		http.Error(w, "index.html not found", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(b)
}

func (a *API) serveAuth(w http.ResponseWriter, r *http.Request) {
	a.ensureCSRF(w, r)
	b, err := fs.ReadFile(a.Web, "auth.html")
	if err != nil {
		http.Error(w, "auth.html not found", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(b)
}

func (a *API) internal(w http.ResponseWriter, err error) {
	if a.Log != nil && err != nil {
		a.Log.Printf("internal error: %v", err)
	}
	a.fail(w, http.StatusInternalServerError, "Internal server error")
}
