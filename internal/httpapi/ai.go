package httpapi

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"jotxt/internal/ai"
	"jotxt/internal/store"
)

func (a *API) aiPresets(w http.ResponseWriter, r *http.Request) {
	a.json(w, http.StatusOK, map[string]any{"presets": ai.Presets()})
}

type aiConfigResponse struct {
	Provider string        `json:"provider"`
	BaseURL  string        `json:"baseUrl"`
	Model    string        `json:"model"`
	KeySet   bool          `json:"keySet"`
	Enabled  bool          `json:"enabled"`
	Quota    int           `json:"quota"`
	Usage    store.AIUsage `json:"usage"`
	Source   string        `json:"source"`
	Presets  []ai.Preset   `json:"presets"`
}

func (a *API) getAIConfig(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	cfg, err := a.Store.GetAIConfig(u.ID)
	if err != nil {
		a.internal(w, err)
		return
	}
	site, _ := a.Store.GetSiteSettings()
	provider := cfg.Provider
	baseURL := cfg.BaseURL
	model := cfg.Model
	keySet := cfg.KeySet
	enabled := cfg.Enabled
	quota := cfg.Quota
	source := "user"
	if provider == "" {
		provider = site.DefaultAIProvider
		baseURL = site.DefaultAIBaseURL
		model = site.DefaultAIModel
		source = "admin"
	}
	if !keySet && site.DefaultAIKeySet {
		keySet = true
		source = "admin"
	}
	if quota < 0 {
		quota = site.DefaultAIQuota
	}
	resp := aiConfigResponse{
		Provider: provider, BaseURL: baseURL, Model: model, KeySet: keySet,
		Enabled: enabled, Quota: quota, Usage: cfg.Usage, Source: source, Presets: ai.Presets(),
	}
	a.json(w, http.StatusOK, resp)
}

type aiConfigPatch struct {
	Provider string `json:"provider"`
	BaseURL  string `json:"baseUrl"`
	Model    string `json:"model"`
	APIKey   string `json:"apiKey"`
	ClearKey bool   `json:"clearKey"`
	Enabled  *bool  `json:"enabled"`
}

func (a *API) saveAIConfig(w http.ResponseWriter, r *http.Request) {
	var req aiConfigPatch
	if !a.decode(w, r, &req) {
		return
	}
	if req.BaseURL != "" {
		u, err := url.Parse(req.BaseURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			a.fail(w, http.StatusBadRequest, "AI base URL must be a valid http(s) URL")
			return
		}
	}
	u := userFrom(r)
	cfg, err := a.Store.SaveAIConfig(u.ID, store.AIConfigPatch{
		Provider: req.Provider, BaseURL: req.BaseURL, Model: req.Model,
		APIKey: req.APIKey, ClearKey: req.ClearKey, Enabled: req.Enabled,
	})
	if err != nil {
		a.internal(w, err)
		return
	}
	a.audit(r, u, "ai.settings", u.ID, cfg.Provider+" "+cfg.Model)
	a.getAIConfig(w, r)
}

func (a *API) resolveAIConfig(u *store.User) (ai.Config, store.SiteSettings, int, error) {
	site, err := a.Store.GetSiteSettings()
	if err != nil {
		return ai.Config{}, site, 0, err
	}
	cfg, err := a.Store.GetAIConfig(u.ID)
	if err != nil {
		return ai.Config{}, site, 0, err
	}
	provider := cfg.Provider
	baseURL := cfg.BaseURL
	model := cfg.Model
	key := cfg.APIKey
	if provider == "" {
		provider = site.DefaultAIProvider
		baseURL = site.DefaultAIBaseURL
		model = site.DefaultAIModel
	}
	if key == "" {
		key = site.DefaultAIKey
	}
	quota := cfg.Quota
	if quota < 0 {
		quota = site.DefaultAIQuota
	}
	if !cfg.Enabled {
		return ai.Config{}, site, quota, errors.New("AI is disabled in your settings")
	}
	if quota < 0 {
		return ai.Config{}, site, quota, errors.New("AI is disabled by the administrator")
	}
	return ai.Config{
		Provider: provider, BaseURL: baseURL, Model: model, APIKey: key,
		AllowPrivate: site.AIAllowPrivate || a.AllowPrivateAI,
	}, site, quota, nil
}

func (a *API) testAI(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	cfg, _, _, err := a.resolveAIConfig(u)
	if err != nil {
		a.fail(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := ai.Chat(r.Context(), cfg, "You are a health check. Reply with one short sentence.", []ai.Message{
		{Role: "user", Content: "Reply with the single word OK."},
	}, 32)
	if err != nil {
		a.fail(w, http.StatusBadGateway, err.Error())
		return
	}
	a.audit(r, u, "ai.test", u.ID, cfg.Provider+" "+cfg.Model)
	a.json(w, http.StatusOK, map[string]any{"ok": true, "text": res.Text})
}

type aiChatRequest struct {
	Messages  []ai.Message `json:"messages"`
	System    string       `json:"system"`
	MaxTokens int          `json:"maxTokens"`
}

func (a *API) aiChat(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	cfg, _, quota, err := a.resolveAIConfig(u)
	if err != nil {
		a.fail(w, http.StatusBadRequest, err.Error())
		return
	}
	var req aiChatRequest
	if !a.decode(w, r, &req) {
		return
	}
	if len(req.Messages) == 0 || len(req.Messages) > 30 {
		a.fail(w, http.StatusBadRequest, "Provide between 1 and 30 messages")
		return
	}
	total := len(req.System)
	for i := range req.Messages {
		req.Messages[i].Content = strings.TrimSpace(req.Messages[i].Content)
		if req.Messages[i].Content == "" {
			a.fail(w, http.StatusBadRequest, "Messages cannot be empty")
			return
		}
		if req.Messages[i].Role != "user" && req.Messages[i].Role != "assistant" {
			a.fail(w, http.StatusBadRequest, "Message role must be user or assistant")
			return
		}
		total += len(req.Messages[i].Content)
	}
	if total > 60000 {
		a.fail(w, http.StatusRequestEntityTooLarge, "AI request is too large")
		return
	}
	usage, _ := a.Store.AIUsage(u.ID)
	if quota > 0 && usage.Requests >= quota {
		a.fail(w, http.StatusTooManyRequests, "Monthly AI quota reached")
		return
	}
	res, err := ai.Chat(r.Context(), cfg, req.System, req.Messages, req.MaxTokens)
	if err != nil {
		a.fail(w, http.StatusBadGateway, err.Error())
		return
	}
	promptChars := res.PromptChars
	completionChars := res.CompletionChars
	if promptChars == 0 {
		promptChars = total
	}
	if completionChars == 0 {
		completionChars = len(res.Text)
	}
	_ = a.Store.RecordAIUsage(u.ID, cfg.Provider, cfg.Model, promptChars, completionChars)
	a.audit(r, u, "ai.chat", u.ID, cfg.Provider+" "+cfg.Model)
	a.json(w, http.StatusOK, map[string]any{
		"text":  res.Text,
		"usage": store.AIUsage{Requests: usage.Requests + 1, PromptChar: usage.PromptChar + promptChars, ReplyChar: usage.ReplyChar + completionChars},
	})
}
