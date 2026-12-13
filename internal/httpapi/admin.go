package httpapi

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"jotxt/internal/mail"
	"jotxt/internal/secure"
	"jotxt/internal/store"
)

type adminUserRow struct {
	store.User
	PageCount   int `json:"pageCount"`
	PublicCount int `json:"publicCount"`
}

func (a *API) adminOverview(w http.ResponseWriter, r *http.Request) {
	if a.requireAdmin(w, r) == nil {
		return
	}
	stats, err := a.Store.AdminStats(dirSize(a.FilesDir))
	if err != nil {
		a.internal(w, err)
		return
	}
	audit, _ := a.Store.ListAudit(25)
	a.json(w, http.StatusOK, map[string]any{"stats": stats, "audit": audit})
}

func dirSize(root string) int64 {
	var total int64
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() {
			if info, err := d.Info(); err == nil {
				total += info.Size()
			}
		}
		return nil
	})
	return total
}

func (a *API) adminListUsers(w http.ResponseWriter, r *http.Request) {
	if a.requireAdmin(w, r) == nil {
		return
	}
	users, err := a.Store.ListUsers(r.URL.Query().Get("q"))
	if err != nil {
		a.internal(w, err)
		return
	}
	rows := make([]adminUserRow, 0, len(users))
	for _, u := range users {
		total, public, _ := a.Store.UserPageCounts(u.ID)
		rows = append(rows, adminUserRow{User: u, PageCount: total, PublicCount: public})
	}
	a.json(w, http.StatusOK, map[string]any{"users": rows})
}

type adminCreateUserRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

func (a *API) adminCreateUser(w http.ResponseWriter, r *http.Request) {
	actor := a.requireAdmin(w, r)
	if actor == nil {
		return
	}
	var req adminCreateUserRequest
	if !a.decode(w, r, &req) {
		return
	}
	u, err := a.Store.CreateUser(req.Username, req.Email, req.Password, req.Role, true)
	if err != nil {
		a.authError(w, err)
		return
	}
	a.audit(r, actor, "admin.user.create", u.ID, u.Username+" ("+u.Role+")")
	a.json(w, http.StatusCreated, map[string]any{"user": u})
}

type adminPatchUserRequest struct {
	Role    string `json:"role"`
	Status  string `json:"status"`
	AIQuota *int   `json:"aiQuota"`
}

func (a *API) adminPatchUser(w http.ResponseWriter, r *http.Request) {
	actor := a.requireAdmin(w, r)
	if actor == nil {
		return
	}
	var req adminPatchUserRequest
	if !a.decode(w, r, &req) {
		return
	}
	u, err := a.Store.UpdateUserAdmin(r.PathValue("id"), store.AdminUserPatch{Role: req.Role, Status: req.Status, AIQuota: req.AIQuota})
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			a.fail(w, http.StatusNotFound, "user not found")
		case errors.Is(err, store.ErrForbidden):
			a.fail(w, http.StatusForbidden, err.Error())
		default:
			a.internal(w, err)
		}
		return
	}
	a.audit(r, actor, "admin.user.update", u.ID, u.Username+" "+u.Role+" "+u.Status)
	a.json(w, http.StatusOK, map[string]any{"user": u})
}

type adminPasswordRequest struct {
	Password string `json:"password"`
}

func (a *API) adminSetPassword(w http.ResponseWriter, r *http.Request) {
	actor := a.requireAdmin(w, r)
	if actor == nil {
		return
	}
	var req adminPasswordRequest
	if !a.decode(w, r, &req) {
		return
	}
	if err := a.Store.SetPassword(r.PathValue("id"), req.Password); err != nil {
		if errors.Is(err, secure.ErrInvalidPassword) {
			a.authError(w, err)
			return
		}
		a.internal(w, err)
		return
	}
	a.audit(r, actor, "admin.user.password", r.PathValue("id"), "")
	a.json(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *API) adminDeleteUser(w http.ResponseWriter, r *http.Request) {
	actor := a.requireAdmin(w, r)
	if actor == nil {
		return
	}
	if r.PathValue("id") == actor.ID {
		a.fail(w, http.StatusForbidden, "You cannot delete your own account")
		return
	}
	if err := a.Store.DeleteUser(r.PathValue("id")); err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			a.fail(w, http.StatusNotFound, "user not found")
		case errors.Is(err, store.ErrForbidden):
			a.fail(w, http.StatusForbidden, err.Error())
		default:
			a.internal(w, err)
		}
		return
	}
	_ = os.RemoveAll(filepath.Join(a.FilesDir, r.PathValue("id")))
	a.audit(r, actor, "admin.user.delete", r.PathValue("id"), "")
	a.json(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *API) adminListInvites(w http.ResponseWriter, r *http.Request) {
	if a.requireAdmin(w, r) == nil {
		return
	}
	invites, err := a.Store.ListInvites()
	if err != nil {
		a.internal(w, err)
		return
	}
	a.json(w, http.StatusOK, map[string]any{"invites": invites})
}

type adminInviteRequest struct {
	Email string `json:"email"`
	Role  string `json:"role"`
	Days  int    `json:"days"`
}

type adminInviteResponse struct {
	Invite store.CreatedInvite `json:"invite"`
	URL    string              `json:"url"`
	Email  string              `json:"email,omitempty"`
	Error  string              `json:"emailError,omitempty"`
}

func (a *API) adminCreateInvite(w http.ResponseWriter, r *http.Request) {
	actor := a.requireAdmin(w, r)
	if actor == nil {
		return
	}
	var req adminInviteRequest
	if !a.decode(w, r, &req) {
		return
	}
	days := req.Days
	if days <= 0 {
		days = 7
	}
	if days > 365 {
		days = 365
	}
	created, err := a.Store.CreateInvite(req.Email, req.Role, actor.ID, time.Duration(days)*24*time.Hour)
	if err != nil {
		a.authError(w, err)
		return
	}
	link := a.inviteURL(r, created.Code)
	resp := adminInviteResponse{Invite: *created, URL: link}
	a.audit(r, actor, "admin.invite.create", created.Invite.ID, created.Invite.Email)
	if req.Email != "" {
		site, _ := a.Store.GetSiteSettings()
		if site.SMTPEnabled {
			subject := "You are invited to " + site.SiteName
			text := "You have been invited to " + site.SiteName + ".\n\nCreate your account here:\n" + link + "\n\nThis invitation expires in " + strconv.Itoa(days) + " days."
			html := "<p>You have been invited to <strong>" + mail.EscapeHTML(site.SiteName) + "</strong>.</p><p><a href=\"" + mail.EscapeHTML(link) + "\">Create your account</a></p><p>This invitation expires in " + strconv.Itoa(days) + " days.</p>"
			if err := a.sendSiteMail(r.Context(), site, req.Email, subject, text, html); err != nil {
				resp.Email = req.Email
				resp.Error = err.Error()
			} else {
				resp.Email = req.Email
			}
		}
	}
	a.json(w, http.StatusCreated, resp)
}

func (a *API) adminDeleteInvite(w http.ResponseWriter, r *http.Request) {
	actor := a.requireAdmin(w, r)
	if actor == nil {
		return
	}
	if err := a.Store.DeleteInvite(r.PathValue("id")); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			a.fail(w, http.StatusNotFound, "invite not found")
			return
		}
		a.internal(w, err)
		return
	}
	a.audit(r, actor, "admin.invite.delete", r.PathValue("id"), "")
	a.json(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *API) inviteURL(r *http.Request, code string) string {
	scheme := "http"
	if a.isSecure(r) {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s/login?invite=%s", scheme, r.Host, url.QueryEscape(code))
}

type adminSettingsRequest struct {
	store.SiteSettings
	SMTPPassword      string `json:"smtpPassword"`
	ClearSMTPPassword bool   `json:"clearSmtpPassword"`
	DefaultAIKey      string `json:"defaultAiKey"`
	ClearAIKey        bool   `json:"clearAiKey"`
}

func maskSettings(site store.SiteSettings) store.SiteSettings {
	site.SMTPPassword = ""
	site.DefaultAIKey = ""
	return site
}

func (a *API) adminGetSettings(w http.ResponseWriter, r *http.Request) {
	if a.requireAdmin(w, r) == nil {
		return
	}
	site, err := a.Store.GetSiteSettings()
	if err != nil {
		a.internal(w, err)
		return
	}
	a.json(w, http.StatusOK, map[string]any{"settings": maskSettings(site)})
}

func (a *API) adminSaveSettings(w http.ResponseWriter, r *http.Request) {
	actor := a.requireAdmin(w, r)
	if actor == nil {
		return
	}
	var req adminSettingsRequest
	if !a.decode(w, r, &req) {
		return
	}
	site := req.SiteSettings
	site.SiteName = strings.TrimSpace(site.SiteName)
	if site.SiteName == "" {
		site.SiteName = "JOTXT"
	}
	if len(site.SiteName) > 80 {
		a.fail(w, http.StatusBadRequest, "Site name is too long")
		return
	}
	if site.DefaultAIQuota < -1 {
		site.DefaultAIQuota = -1
	}
	if site.SMTPEnabled {
		if err := (mail.Config{
			Host: site.SMTPHost, Port: site.SMTPPort, Username: site.SMTPUsername,
			Password: "", From: site.SMTPFrom, TLS: site.SMTPTLS,
		}).Validate(); err != nil {
			a.fail(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	var smtpPtr *string
	if req.ClearSMTPPassword {
		empty := ""
		smtpPtr = &empty
	} else if req.SMTPPassword != "" {
		smtpPtr = &req.SMTPPassword
	}
	var aiPtr *string
	if req.ClearAIKey {
		empty := ""
		aiPtr = &empty
	} else if req.DefaultAIKey != "" {
		aiPtr = &req.DefaultAIKey
	}
	if err := a.Store.SaveSiteSettings(site, smtpPtr, aiPtr); err != nil {
		a.internal(w, err)
		return
	}
	a.audit(r, actor, "admin.settings.update", "site", "")
	site, _ = a.Store.GetSiteSettings()
	a.json(w, http.StatusOK, map[string]any{"settings": maskSettings(site)})
}

type testEmailRequest struct {
	To string `json:"to"`
}

func (a *API) adminTestEmail(w http.ResponseWriter, r *http.Request) {
	actor := a.requireAdmin(w, r)
	if actor == nil {
		return
	}
	var req testEmailRequest
	if !a.decode(w, r, &req) {
		return
	}
	site, err := a.Store.GetSiteSettings()
	if err != nil {
		a.internal(w, err)
		return
	}
	if !site.SMTPEnabled {
		a.fail(w, http.StatusBadRequest, "SMTP is disabled")
		return
	}
	if strings.TrimSpace(req.To) == "" {
		req.To = actor.Email
	}
	subject := "JOTXT test email"
	text := "This is a test email from " + site.SiteName + ". SMTP is configured correctly."
	html := "<p>This is a test email from <strong>" + mail.EscapeHTML(site.SiteName) + "</strong>. SMTP is configured correctly.</p>"
	if err := a.sendSiteMail(r.Context(), site, req.To, subject, text, html); err != nil {
		a.fail(w, http.StatusBadGateway, err.Error())
		return
	}
	a.audit(r, actor, "admin.smtp.test", req.To, "")
	a.json(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *API) adminBackup(w http.ResponseWriter, r *http.Request) {
	actor := a.requireAdmin(w, r)
	if actor == nil {
		return
	}
	tmp, err := os.CreateTemp("", "jotxt-backup-*.db")
	if err != nil {
		a.internal(w, err)
		return
	}
	path := tmp.Name()
	tmp.Close()
	defer os.Remove(path)
	if err := a.Store.BackupTo(path); err != nil {
		a.internal(w, err)
		return
	}
	name := "jotxt-backup-" + time.Now().UTC().Format("20060102-150405") + ".db"
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+name+"\"")
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, r, path)
	a.audit(r, actor, "admin.backup", name, "")
}

func (a *API) adminPurgeTrash(w http.ResponseWriter, r *http.Request) {
	actor := a.requireAdmin(w, r)
	if actor == nil {
		return
	}
	candidates, err := a.trashedMediaCandidates()
	if err != nil {
		a.internal(w, err)
		return
	}
	n, err := a.Store.PurgeTrash("")
	if err != nil {
		a.internal(w, err)
		return
	}
	deletedFiles := 0
	for ownerID, names := range candidates {
		deleted, _, err := a.deleteUnreferencedMedia(ownerID, names)
		if err != nil {
			if a.Log != nil {
				a.Log.Printf("clean media after purging trash for %s: %v", ownerID, err)
			}
			continue
		}
		deletedFiles += deleted
	}
	a.audit(r, actor, "admin.trash.purge", "", strconv.Itoa(n)+" pages, "+strconv.Itoa(deletedFiles)+" files")
	a.json(w, http.StatusOK, map[string]any{"ok": true, "deleted": n, "deletedFiles": deletedFiles})
}

func (a *API) trashedMediaCandidates() (map[string]map[string]bool, error) {
	users, err := a.Store.ListUsers("")
	if err != nil {
		return nil, err
	}
	out := map[string]map[string]bool{}
	for _, user := range users {
		pages, err := a.Store.ListPages(user.ID, true, false)
		if err != nil {
			return nil, err
		}
		for _, page := range pages {
			detail, err := a.Store.GetPage(user.ID, page.ID)
			if err != nil {
				return nil, err
			}
			names := pageMediaNames(detail, user.ID)
			if len(names) == 0 {
				continue
			}
			if out[user.ID] == nil {
				out[user.ID] = map[string]bool{}
			}
			for name := range names {
				out[user.ID][name] = true
			}
		}
	}
	return out, nil
}

func (a *API) adminListPages(w http.ResponseWriter, r *http.Request) {
	if a.requireAdmin(w, r) == nil {
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	rows, err := a.Store.AdminListPages(r.URL.Query().Get("q"), r.URL.Query().Get("public") == "1", limit)
	if err != nil {
		a.internal(w, err)
		return
	}
	a.json(w, http.StatusOK, map[string]any{"pages": rows})
}

func (a *API) adminDeletePage(w http.ResponseWriter, r *http.Request) {
	actor := a.requireAdmin(w, r)
	if actor == nil {
		return
	}
	id := r.PathValue("id")
	detail, err := a.Store.GetPageAny(id)
	if errors.Is(err, store.ErrNotFound) {
		a.fail(w, http.StatusNotFound, "page not found")
		return
	}
	if err != nil {
		a.internal(w, err)
		return
	}
	ownerID := detail.OwnerID
	candidates := pageMediaNames(detail, ownerID)
	if err := a.Store.DeletePageAny(id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			a.fail(w, http.StatusNotFound, "page not found")
			return
		}
		a.internal(w, err)
		return
	}
	deletedFiles := 0
	if ownerID != "" {
		deletedFiles, _, err = a.deleteUnreferencedMedia(ownerID, candidates)
		if err != nil && a.Log != nil {
			a.Log.Printf("clean media after admin deleting page %s: %v", id, err)
		}
	}
	a.audit(r, actor, "admin.page.delete", id, strconv.Itoa(deletedFiles)+" files")
	a.json(w, http.StatusOK, map[string]any{"ok": true, "deletedFiles": deletedFiles})
}

func (a *API) adminAudit(w http.ResponseWriter, r *http.Request) {
	if a.requireAdmin(w, r) == nil {
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	entries, err := a.Store.ListAudit(limit)
	if err != nil {
		a.internal(w, err)
		return
	}
	a.json(w, http.StatusOK, map[string]any{"audit": entries})
}
