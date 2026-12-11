package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Config struct {
	Provider     string
	BaseURL      string
	Model        string
	APIKey       string
	AllowPrivate bool
}

type Result struct {
	Text            string
	PromptChars     int
	CompletionChars int
}

type Preset struct {
	ID           string `json:"id"`
	Label        string `json:"label"`
	BaseURL      string `json:"baseUrl"`
	DefaultModel string `json:"defaultModel"`
	Kind         string `json:"kind"`
	NeedsKey     bool   `json:"needsKey"`
}

var presets = []Preset{
	{"openai", "OpenAI", "https://api.openai.com/v1", "gpt-4o-mini", "openai", true},
	{"anthropic", "Anthropic Claude", "https://api.anthropic.com/v1", "claude-3-5-sonnet-latest", "anthropic", true},
	{"gemini", "Google Gemini", "https://generativelanguage.googleapis.com/v1beta", "gemini-2.0-flash", "gemini", true},
	{"deepseek", "DeepSeek", "https://api.deepseek.com/v1", "deepseek-chat", "openai", true},
	{"moonshot", "Moonshot Kimi", "https://api.moonshot.cn/v1", "moonshot-v1-8k", "openai", true},
	{"zhipu", "Zhipu GLM", "https://open.bigmodel.cn/api/paas/v4", "glm-4-flash", "openai", true},
	{"qwen", "Alibaba Qwen", "https://dashscope.aliyuncs.com/compatible-mode/v1", "qwen-plus", "openai", true},
	{"baidu", "Baidu Qianfan", "https://qianfan.baidubce.com/v2", "ernie-4.0-turbo-8k", "openai", true},
	{"doubao", "ByteDance Doubao", "https://ark.cn-beijing.volces.com/api/v3", "", "openai", true},
	{"xai", "xAI Grok", "https://api.x.ai/v1", "grok-2-latest", "openai", true},
	{"mistral", "Mistral AI", "https://api.mistral.ai/v1", "mistral-small-latest", "openai", true},
	{"groq", "Groq", "https://api.groq.com/openai/v1", "llama-3.3-70b-versatile", "openai", true},
	{"openrouter", "OpenRouter", "https://openrouter.ai/api/v1", "openrouter/auto", "openai", true},
	{"ollama", "Ollama (local)", "http://localhost:11434/v1", "llama3.2", "openai", false},
	{"custom", "Custom OpenAI-compatible API", "", "", "openai", false},
}

func Presets() []Preset { return presets }

func preset(id string) (Preset, bool) {
	for _, p := range presets {
		if p.ID == id {
			return p, true
		}
	}
	return Preset{}, false
}

func resolve(cfg Config) (Config, Preset, error) {
	cfg.Provider = strings.ToLower(strings.TrimSpace(cfg.Provider))
	if cfg.Provider == "" {
		cfg.Provider = "openai"
	}
	p, ok := preset(cfg.Provider)
	if !ok {
		// Unknown provider ids are treated as a custom OpenAI-compatible API.
		p = Preset{ID: cfg.Provider, Label: cfg.Provider, Kind: "openai"}
	}
	if strings.TrimSpace(cfg.BaseURL) == "" {
		cfg.BaseURL = p.BaseURL
	}
	cfg.BaseURL = strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if cfg.BaseURL == "" {
		return cfg, p, errors.New("AI base URL is required")
	}
	if strings.TrimSpace(cfg.Model) == "" {
		cfg.Model = p.DefaultModel
	}
	if strings.TrimSpace(cfg.Model) == "" {
		return cfg, p, errors.New("AI model is required")
	}
	if p.NeedsKey && strings.TrimSpace(cfg.APIKey) == "" {
		return cfg, p, errors.New("AI API key is required")
	}
	return cfg, p, nil
}

func Chat(ctx context.Context, cfg Config, system string, messages []Message, maxTokens int) (*Result, error) {
	cfg, p, err := resolve(cfg)
	if err != nil {
		return nil, err
	}
	if maxTokens <= 0 || maxTokens > 8192 {
		maxTokens = 2048
	}
	client := safeHTTPClient(cfg.AllowPrivate)
	switch p.Kind {
	case "anthropic":
		return chatAnthropic(ctx, client, cfg, system, messages, maxTokens)
	case "gemini":
		return chatGemini(ctx, client, cfg, system, messages, maxTokens)
	default:
		return chatOpenAI(ctx, client, cfg, system, messages, maxTokens)
	}
}

func chatOpenAI(ctx context.Context, client *http.Client, cfg Config, system string, messages []Message, maxTokens int) (*Result, error) {
	payload := map[string]any{
		"model":       cfg.Model,
		"max_tokens":  maxTokens,
		"temperature": 0.4,
		"messages":    withSystem(system, messages),
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			Prompt     int `json:"prompt_tokens"`
			Completion int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := doJSON(ctx, client, http.MethodPost, cfg.BaseURL+"/chat/completions", map[string]string{
		"Authorization": "Bearer " + cfg.APIKey,
	}, payload, &out); err != nil {
		return nil, err
	}
	if len(out.Choices) == 0 {
		return nil, errors.New("AI provider returned no choices")
	}
	text := strings.TrimSpace(out.Choices[0].Message.Content)
	if text == "" {
		return nil, errors.New("AI provider returned an empty response")
	}
	return &Result{Text: text, PromptChars: out.Usage.Prompt, CompletionChars: out.Usage.Completion}, nil
}

func chatAnthropic(ctx context.Context, client *http.Client, cfg Config, system string, messages []Message, maxTokens int) (*Result, error) {
	payload := map[string]any{
		"model":      cfg.Model,
		"max_tokens": maxTokens,
		"messages":   messages,
	}
	if strings.TrimSpace(system) != "" {
		payload["system"] = system
	}
	var out struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Usage struct {
			Input  int `json:"input_tokens"`
			Output int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := doJSON(ctx, client, http.MethodPost, cfg.BaseURL+"/messages", map[string]string{
		"x-api-key":         cfg.APIKey,
		"anthropic-version": "2023-06-01",
	}, payload, &out); err != nil {
		return nil, err
	}
	var parts []string
	for _, part := range out.Content {
		if part.Type == "text" && strings.TrimSpace(part.Text) != "" {
			parts = append(parts, strings.TrimSpace(part.Text))
		}
	}
	text := strings.TrimSpace(strings.Join(parts, "\n\n"))
	if text == "" {
		return nil, errors.New("AI provider returned an empty response")
	}
	return &Result{Text: text, PromptChars: out.Usage.Input, CompletionChars: out.Usage.Output}, nil
}

func chatGemini(ctx context.Context, client *http.Client, cfg Config, system string, messages []Message, maxTokens int) (*Result, error) {
	contents := make([]map[string]any, 0, len(messages))
	for _, msg := range messages {
		role := "user"
		if msg.Role == "assistant" {
			role = "model"
		}
		contents = append(contents, map[string]any{
			"role":  role,
			"parts": []map[string]string{{"text": msg.Content}},
		})
	}
	payload := map[string]any{
		"contents":         contents,
		"generationConfig": map[string]any{"maxOutputTokens": maxTokens, "temperature": 0.4},
	}
	if strings.TrimSpace(system) != "" {
		payload["systemInstruction"] = map[string]any{"parts": []map[string]string{{"text": system}}}
	}
	endpoint := cfg.BaseURL + "/models/" + url.PathEscape(cfg.Model) + ":generateContent?key=" + url.QueryEscape(cfg.APIKey)
	var out struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
		Usage struct {
			Prompt     int `json:"promptTokenCount"`
			Completion int `json:"candidatesTokenCount"`
		} `json:"usageMetadata"`
	}
	if err := doJSON(ctx, client, http.MethodPost, endpoint, nil, payload, &out); err != nil {
		return nil, err
	}
	var parts []string
	for _, candidate := range out.Candidates {
		for _, part := range candidate.Content.Parts {
			if strings.TrimSpace(part.Text) != "" {
				parts = append(parts, strings.TrimSpace(part.Text))
			}
		}
	}
	text := strings.TrimSpace(strings.Join(parts, "\n\n"))
	if text == "" {
		return nil, errors.New("AI provider returned an empty response")
	}
	return &Result{Text: text, PromptChars: out.Usage.Prompt, CompletionChars: out.Usage.Completion}, nil
}

func withSystem(system string, messages []Message) []Message {
	if strings.TrimSpace(system) == "" {
		return messages
	}
	out := make([]Message, 0, len(messages)+1)
	out = append(out, Message{Role: "system", Content: system})
	out = append(out, messages...)
	return out
}

func doJSON(ctx context.Context, client *http.Client, method, endpoint string, headers map[string]string, payload any, out any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "JOTXT/AI")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("AI request failed: %w", err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		var errBody struct {
			Error any `json:"error"`
		}
		_ = json.Unmarshal(raw, &errBody)
		msg := providerError(errBody.Error)
		if msg == "" {
			msg = strings.TrimSpace(string(raw))
			if len(msg) > 300 {
				msg = msg[:300]
			}
		}
		if msg == "" {
			msg = "HTTP " + strconv.Itoa(res.StatusCode)
		}
		return fmt.Errorf("AI provider error (%d): %s", res.StatusCode, msg)
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("AI provider returned invalid JSON: %w", err)
	}
	return nil
}

func providerError(v any) string {
	switch e := v.(type) {
	case string:
		return e
	case map[string]any:
		if msg, ok := e["message"].(string); ok {
			return msg
		}
	}
	return ""
}

func safeHTTPClient(allowPrivate bool) *http.Client {
	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	transport := &http.Transport{
		Proxy:                 nil,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 60 * time.Second,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, err
			}
			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil {
				return nil, err
			}
			for _, addr := range ips {
				if !allowPrivate && isPrivateIP(addr.IP) {
					continue
				}
				conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(addr.IP.String(), port))
				if err == nil {
					return conn, nil
				}
			}
			return nil, errors.New("AI host is not allowed or could not be reached")
		},
	}
	return &http.Client{
		Transport: transport,
		Timeout:   90 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return errors.New("too many redirects")
			}
			if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
				return errors.New("invalid redirect scheme")
			}
			return nil
		},
	}
}

func isPrivateIP(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsUnspecified() || ip.IsMulticast()
}
