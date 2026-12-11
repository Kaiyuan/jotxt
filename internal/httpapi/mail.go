package httpapi

import (
	"context"
	"time"

	"jotxt/internal/mail"
	"jotxt/internal/store"
)

func mailConfigFromSite(site store.SiteSettings) mail.Config {
	return mail.Config{
		Host:     site.SMTPHost,
		Port:     site.SMTPPort,
		Username: site.SMTPUsername,
		Password: site.SMTPPassword,
		From:     site.SMTPFrom,
		TLS:      site.SMTPTLS,
	}
}

func (a *API) sendSiteMail(parent context.Context, site store.SiteSettings, to, subject, text, html string) error {
	ctx, cancel := context.WithTimeout(parent, 25*time.Second)
	defer cancel()
	return mail.Send(ctx, mailConfigFromSite(site), to, subject, text, html)
}
