package launcher

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"

	"jotxt/internal/platform"
)

func TestMain(m *testing.M) {
	if os.Getenv("JOTXT_TEST_HELPER_SERVER") == "1" {
		os.Exit(runHelperServer())
	}
	os.Exit(m.Run())
}

// runHelperServer mimics the detached `jotxt run` child used by service tests.
func runHelperServer() int {
	addr := os.Getenv("JOTXT_ADDR")
	if addr == "" {
		addr = ":58680"
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return 1
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(rw http.ResponseWriter, _ *http.Request) {
		rw.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(rw, `{"ok":true}`)
	})
	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh
	_ = srv.Close()
	return 0
}

func TestLanguageHelpers(t *testing.T) {
	cases := map[string]string{
		"en":        LangEN,
		"en-US":     LangEN,
		"zh":        LangZhCN,
		"zh-CN":     LangZhCN,
		"zh_CN":     LangZhCN,
		"zh-Hans":   LangZhCN,
		"zh-TW":     LangZhTW,
		"zh-HK":     LangZhTW,
		"zh-Hant":   LangZhTW,
		"ja":        LangJa,
		"ja-JP":     LangJa,
		"ko":        LangKo,
		"ko-KR":     LangKo,
		"fr":        "",
		"zh-frobiz": "",
		"":          "",
	}
	for input, want := range cases {
		if got := NormalizeLanguage(input); got != want {
			t.Errorf("NormalizeLanguage(%q) = %q, want %q", input, got, want)
		}
	}
	t.Setenv("LANG", "zh_CN.UTF-8")
	if got := DetectLanguage(); got != LangZhCN {
		t.Errorf("DetectLanguage() = %q, want %q", got, LangZhCN)
	}
}

func TestTranslationsComplete(t *testing.T) {
	base := messages[LangEN]
	if len(base) == 0 {
		t.Fatal("missing English translations")
	}
	for lang, table := range messages {
		for key := range base {
			if strings.TrimSpace(table[key]) == "" {
				t.Errorf("language %s is missing translation for %q", lang, key)
			}
		}
		for key := range table {
			if _, ok := base[key]; !ok {
				t.Errorf("language %s has unknown key %q", lang, key)
			}
		}
	}
	for _, lang := range []string{LangEN, LangZhCN, LangZhTW, LangJa, LangKo} {
		if _, ok := messages[lang]; !ok {
			t.Errorf("missing translation table for %s", lang)
		}
	}
}

func TestLocalURL(t *testing.T) {
	cases := map[string]string{
		":58680":             "http://127.0.0.1:58680/",
		"0.0.0.0:9090":       "http://127.0.0.1:9090/",
		"127.0.0.1:8080":     "http://127.0.0.1:8080/",
		"[::]:7000":          "http://127.0.0.1:7000/",
		"127.0.0.1:abc":      "http://127.0.0.1:58680/",
		"http://example.com": "http://127.0.0.1:58680/",
	}
	for input, want := range cases {
		if got := LocalURL(input); got != want {
			t.Errorf("LocalURL(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestParseCLI(t *testing.T) {
	cases := []struct {
		args    []string
		cmd     string
		extra   string
		wantErr bool
	}{
		{args: nil, cmd: "run"},
		{args: []string{"serve", "-addr", "127.0.0.1:1234"}, cmd: "run"},
		{args: []string{"-addr", "127.0.0.1:1234", "-db", "/tmp/x.db"}, cmd: "run"},
		{args: []string{"start", "-config", "/tmp/c"}, cmd: "start"},
		{args: []string{"stop"}, cmd: "stop"},
		{args: []string{"status"}, cmd: "status"},
		{args: []string{"restart"}, cmd: "restart"},
		{args: []string{"init", "-web"}, cmd: "init"},
		{args: []string{"update", "-check"}, cmd: "update"},
		{args: []string{"version"}, cmd: "version"},
		{args: []string{"help"}, cmd: "help"},
		{args: []string{"-h"}, cmd: "help"},
		{args: []string{"start", "extra"}, cmd: "start", extra: "extra"},
		{args: []string{"bogus"}, cmd: "bogus", wantErr: true},
		{args: []string{"run", "-nope"}, cmd: "run", wantErr: true},
	}
	for _, tc := range cases {
		cmd, opts, extra, err := parseCLI(tc.args)
		if tc.wantErr {
			if err == nil {
				t.Errorf("parseCLI(%q) expected error", tc.args)
			}
			continue
		}
		if err != nil {
			t.Errorf("parseCLI(%q) unexpected error: %v", tc.args, err)
			continue
		}
		if cmd != tc.cmd || extra != tc.extra {
			t.Errorf("parseCLI(%q) = %q, extra %q, opts %+v; want %q, extra %q", tc.args, cmd, extra, opts, tc.cmd, tc.extra)
		}
	}
	// Help flag maps to the help command.
	if cmd, _, _, err := parseCLI([]string{"start", "-h"}); err != nil || cmd != "help" {
		t.Errorf("parseCLI(start -h) = %q, %v; want help", cmd, err)
	}
}

func TestConfigRoundTripAndNormalization(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "jotxt.conf")
	cfg := Config{
		Language:   "zh-cn",
		DataDir:    filepath.Join(dir, "notes"),
		Port:       61234,
		Region:     "cn",
		Accelerate: true,
		Mirror:     DefaultMirror + "/",
	}
	if err := SaveConfig(path, cfg); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("config permissions = %o, want 600", info.Mode().Perm())
	}
	loaded, exists, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if !exists {
		t.Fatal("config should exist")
	}
	if loaded.Language != LangZhCN || loaded.DataDir != cfg.DataDir || loaded.Port != 61234 ||
		loaded.Region != "CN" || !loaded.Accelerate || loaded.Mirror != DefaultMirror {
		t.Errorf("loaded config mismatch: %+v", loaded)
	}

	// Tilde expansion on load.
	if err := os.WriteFile(path, []byte("# comment\nlanguage=ja\ndata_dir=~/jotxt-data\nport=not-a-port\nregion=outside\naccelerate=yes\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	loaded, exists, err = LoadConfig(path)
	if err != nil || !exists {
		t.Fatalf("LoadConfig: %v exists=%v", err, exists)
	}
	home, _ := os.UserHomeDir()
	if loaded.DataDir != filepath.Join(home, "jotxt-data") {
		t.Errorf("tilde data dir = %q", loaded.DataDir)
	}
	if loaded.Port != DefaultPort {
		t.Errorf("invalid port should keep default, got %d", loaded.Port)
	}
	if loaded.Language != LangJa || !loaded.Accelerate {
		t.Errorf("unexpected loaded values: %+v", loaded)
	}
	if loaded.Region != "GLOBAL" {
		t.Errorf("region = %q, want GLOBAL", loaded.Region)
	}
}

func TestLoadConfigMissing(t *testing.T) {
	dir := t.TempDir()
	cfg, exists, err := LoadConfig(filepath.Join(dir, "missing.conf"))
	if err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Fatal("missing config should report exists=false")
	}
	if cfg.Port != DefaultPort || cfg.DataDir != DefaultDataDir() {
		t.Errorf("unexpected base defaults: %+v", cfg)
	}
	cfg, exists, err = LoadConfig(filepath.Join(dir, "missing2.conf"))
	if err != nil || exists {
		t.Fatal(err)
	}
	fb := FallbackConfig()
	if fb.DataDir != "./data" || fb.Port != DefaultPort || fb.Accelerate {
		t.Errorf("unexpected fallback config: %+v", fb)
	}
}

func TestResolveRuntimePrecedence(t *testing.T) {
	dir := t.TempDir()
	cfg := Config{
		Language: LangEN,
		DataDir:  filepath.Join(dir, "cfgdata"),
		Port:     60001,
		Mirror:   DefaultMirror,
	}
	t.Setenv("JOTXT_DATA_DIR", "")
	t.Setenv("JOTXT_ADDR", "")
	t.Setenv("JOTXT_DB", "")
	t.Setenv("JOTXT_TRUST_PROXY", "")
	t.Setenv("JOTXT_ALLOW_PRIVATE_AI", "")

	rt := ResolveRuntime(cfg, "/tmp/x.conf", true, "", "")
	if rt.Addr != ":60001" || rt.DataDir != cfg.DataDir || rt.DBPath != filepath.Join(cfg.DataDir, "jotxt.db") {
		t.Errorf("unexpected runtime: %+v", rt)
	}
	if rt.URL() != "http://127.0.0.1:60001/" || rt.ListenPort() != 60001 || !rt.Configured {
		t.Errorf("unexpected runtime URL/port: %+v", rt)
	}

	t.Setenv("JOTXT_DATA_DIR", filepath.Join(dir, "envdata"))
	t.Setenv("JOTXT_ADDR", ":60002")
	t.Setenv("JOTXT_DB", filepath.Join(dir, "env.db"))
	t.Setenv("JOTXT_TRUST_PROXY", "true")
	t.Setenv("JOTXT_ALLOW_PRIVATE_AI", "1")
	rt = ResolveRuntime(cfg, "/tmp/x.conf", true, "", "")
	if rt.Addr != ":60002" || rt.DataDir != filepath.Join(dir, "envdata") ||
		rt.DBPath != filepath.Join(dir, "env.db") || !rt.TrustProxy || !rt.AllowPrivateAI {
		t.Errorf("env overrides not applied: %+v", rt)
	}

	flagDB := filepath.Join(dir, "flag.db")
	rt = ResolveRuntime(cfg, "/tmp/x.conf", true, "127.0.0.1:60003", flagDB)
	if rt.Addr != "127.0.0.1:60003" || rt.DBPath != flagDB {
		t.Errorf("flag overrides not applied: %+v", rt)
	}
	if rt.URL() != "http://127.0.0.1:60003/" {
		t.Errorf("URL = %q", rt.URL())
	}
}

func TestConfigPathEnv(t *testing.T) {
	t.Setenv("JOTXT_CONFIG", "/tmp/custom.conf")
	if got := ConfigPath(); got != "/tmp/custom.conf" {
		t.Errorf("ConfigPath() = %q", got)
	}
	t.Setenv("JOTXT_CONFIG", "")
	home, _ := os.UserHomeDir()
	if got := ConfigPath(); got != filepath.Join(home, "jotxt.conf") {
		t.Errorf("ConfigPath() = %q", got)
	}
}

func TestRunTerminalWizardLanguageFirst(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "jotxt.conf")
	dataDir := filepath.Join(dir, "my notes")
	detectCalls := 0
	var out strings.Builder
	input := "2\n" + dataDir + "\n61234\nn\n"
	cfg, err := RunTerminalWizard(WizardOptions{
		Input:      strings.NewReader(input),
		Output:     &out,
		ConfigPath: configPath,
		Detect: func() string {
			detectCalls++
			return "CN"
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	text := out.String()
	langIdx := strings.Index(text, "Select language")
	if langIdx < 0 {
		t.Fatalf("language prompt missing:\n%s", text)
	}
	if strings.Index(text[langIdx+1:], "请选择界面语言") >= 0 {
		t.Error("language list should appear before the chosen-language wizard title")
	}
	zhIdx := strings.Index(text, "JOTXT 首次运行设置")
	if zhIdx < 0 || zhIdx < langIdx {
		t.Errorf("setup was not run in the chosen language:\n%s", text)
	}
	if !strings.Contains(text, "配置已保存到") {
		t.Errorf("missing localized saved message:\n%s", text)
	}
	if cfg.Language != LangZhCN || cfg.DataDir != dataDir || cfg.Port != 61234 ||
		cfg.Region != "CN" || cfg.Accelerate {
		t.Errorf("unexpected config: %+v", cfg)
	}
	if detectCalls != 1 {
		t.Errorf("region detector calls = %d, want 1", detectCalls)
	}
	if info, err := os.Stat(dataDir); err != nil || !info.IsDir() {
		t.Errorf("data directory was not created: %v", err)
	}
	loaded, exists, err := LoadConfig(configPath)
	if err != nil || !exists {
		t.Fatalf("saved config missing: %v exists=%v", err, exists)
	}
	if loaded.Language != LangZhCN || loaded.DataDir != dataDir || loaded.Port != 61234 || loaded.Accelerate {
		t.Errorf("saved config mismatch: %+v", loaded)
	}
}

func TestRunTerminalWizardEnglishDefaults(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "jotxt.conf")
	dataDir := filepath.Join(dir, "notes")
	var out strings.Builder
	// Language 1, data dir, empty port (default), empty accelerate (default yes).
	cfg, err := RunTerminalWizard(WizardOptions{
		Input:      strings.NewReader("1\n" + dataDir + "\n\n\n"),
		Output:     &out,
		ConfigPath: configPath,
		Detect:     func() string { return "CN" },
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Language != LangEN || cfg.Port != DefaultPort || !cfg.Accelerate || cfg.DataDir != dataDir {
		t.Errorf("unexpected config: %+v", cfg)
	}
	if !strings.Contains(out.String(), "Select language") || !strings.Contains(out.String(), "JOTXT first-run setup") {
		t.Errorf("unexpected output:\n%s", out.String())
	}
}

func TestRunTerminalWizardGlobalSkipsAcceleration(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "jotxt.conf")
	var out strings.Builder
	cfg, err := RunTerminalWizard(WizardOptions{
		Input:      strings.NewReader("1\n" + filepath.Join(dir, "d") + "\n59999\n"),
		Output:     &out,
		ConfigPath: configPath,
		Detect:     func() string { return "GLOBAL" },
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Region != "GLOBAL" || cfg.Accelerate {
		t.Errorf("unexpected region config: %+v", cfg)
	}
	if strings.Contains(out.String(), "Enable China acceleration") {
		t.Errorf("acceleration prompt should be skipped outside China:\n%s", out.String())
	}
}

func TestRunTerminalWizardInvalidPortRetries(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "jotxt.conf")
	var out strings.Builder
	dataDir := filepath.Join(dir, "d")
	cfg, err := RunTerminalWizard(WizardOptions{
		Input:      strings.NewReader("1\n" + dataDir + "\n99999\n51515\n"),
		Output:     &out,
		ConfigPath: configPath,
		Detect:     func() string { return "GLOBAL" },
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 51515 {
		t.Errorf("port = %d, want 51515", cfg.Port)
	}
	if !strings.Contains(out.String(), "Port must be a number between 1 and 65535.") {
		t.Errorf("missing port validation message:\n%s", out.String())
	}
}

func TestRunTerminalWizardUsesTranslatedLanguage(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "jotxt.conf")
	var out strings.Builder
	dataDir := filepath.Join(dir, "d")
	// Language 3 = Traditional Chinese.
	_, err := RunTerminalWizard(WizardOptions{
		Input:      strings.NewReader("3\n" + dataDir + "\n51616\n"),
		Output:     &out,
		ConfigPath: configPath,
		Detect:     func() string { return "GLOBAL" },
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "JOTXT 首次執行設定") {
		t.Errorf("setup guide not translated:\n%s", out.String())
	}
}

func TestWebWizardFlow(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "jotxt.conf")
	dataDir := filepath.Join(dir, "webnotes")
	wizard, setupURL, err := StartWebWizard(WizardOptions{
		ConfigPath: configPath,
		Detect:     func() string { return "CN" },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer wizard.Close()

	resp, err := http.Get(setupURL)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("setup page status = %d", resp.StatusCode)
	}
	page := string(body)
	for _, want := range []string{"JOTXT setup", "Choose your language", "简体中文", "JOTXT is ready", `"id":"en"`, `"label":"English"`, `"id":"zh-CN"`, `"label":"简体中文"`} {
		if !strings.Contains(page, want) {
			t.Errorf("setup page missing %q", want)
		}
	}
	if strings.Contains(page, `"ID":`) || strings.Contains(page, `"Label":`) {
		t.Error("language options JSON must use lowercase id/label fields")
	}
	if strings.Contains(page, "__I18N__") || strings.Contains(page, "__STATE__") || strings.Contains(page, "__LANGS__") {
		t.Error("setup page still contains template placeholders")
	}

	// Invalid port is rejected without saving.
	badReq, _ := http.NewRequest(http.MethodPost, setupURL+"api/config", strings.NewReader(`{"language":"en","data_dir":"`+dataDir+`","port":0}`))
	badReq.Header.Set("Content-Type", "application/json")
	badResp, err := http.DefaultClient.Do(badReq)
	if err != nil {
		t.Fatal(err)
	}
	var bad json.RawMessage
	_ = json.NewDecoder(badResp.Body).Decode(&bad)
	badResp.Body.Close()
	if badResp.StatusCode != http.StatusBadRequest {
		t.Errorf("invalid port status = %d, want 400", badResp.StatusCode)
	}
	if _, err := os.Stat(configPath); !os.IsNotExist(err) {
		t.Errorf("config should not be saved after invalid request: %v", err)
	}

	payload := `{"language":"zh-CN","data_dir":"` + dataDir + `","port":52345,"accelerate":true}`
	req, _ := http.NewRequest(http.MethodPost, setupURL+"api/config", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	okResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		OK         bool   `json:"ok"`
		ConfigPath string `json:"config_path"`
		URL        string `json:"url"`
		Language   string `json:"language"`
		Error      string `json:"error"`
	}
	if err := json.NewDecoder(okResp.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	okResp.Body.Close()
	if okResp.StatusCode != http.StatusOK || !result.OK {
		t.Fatalf("save failed: status=%d result=%+v", okResp.StatusCode, result)
	}
	if result.URL != "http://127.0.0.1:52345/" || result.ConfigPath != configPath || result.Language != LangZhCN {
		t.Errorf("unexpected save response: %+v", result)
	}

	cfg, err := wizard.Wait()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Language != LangZhCN || cfg.DataDir != dataDir || cfg.Port != 52345 || !cfg.Accelerate {
		t.Errorf("unexpected wizard config: %+v", cfg)
	}
	loaded, exists, err := LoadConfig(configPath)
	if err != nil || !exists {
		t.Fatalf("saved config missing: %v exists=%v", err, exists)
	}
	if loaded.Language != LangZhCN || loaded.DataDir != dataDir || loaded.Port != 52345 || !loaded.Accelerate {
		t.Errorf("saved config mismatch: %+v", loaded)
	}
}

func TestWebWizardRejectsNonJSON(t *testing.T) {
	dir := t.TempDir()
	wizard, setupURL, err := StartWebWizard(WizardOptions{
		ConfigPath: filepath.Join(dir, "jotxt.conf"),
		Detect:     func() string { return "GLOBAL" },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer wizard.Close()
	resp, err := http.Post(setupURL+"api/config", "text/plain", strings.NewReader("hi"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Errorf("status = %d, want 415", resp.StatusCode)
	}
}

func TestCmdInitAndHelp(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "jotxt.conf")
	dataDir := filepath.Join(dir, "initdata")
	t.Setenv("JOTXT_REGION", "CN")
	var out, errOut strings.Builder
	in := strings.NewReader("4\n" + dataDir + "\n53456\ny\n")
	code := execute([]string{"init", "-config", configPath}, nil, "0.0.4", nil, in, &out, &errOut, true)
	if code != 0 {
		t.Fatalf("init exit = %d, stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "セットアップが完了しました") {
		t.Errorf("expected Japanese init completion message, got:\n%s", out.String())
	}
	cfg, exists, err := LoadConfig(configPath)
	if err != nil || !exists {
		t.Fatalf("config missing: %v", err)
	}
	if cfg.Language != LangJa || cfg.DataDir != dataDir || cfg.Port != 53456 || !cfg.Accelerate {
		t.Errorf("unexpected config: %+v", cfg)
	}

	out.Reset()
	errOut.Reset()
	code = execute([]string{"version"}, nil, "0.0.4", nil, strings.NewReader(""), &out, &errOut, false)
	if code != 0 || out.String() != "jotxt 0.0.4\n" {
		t.Errorf("version output = %q code=%d", out.String(), code)
	}
	out.Reset()
	code = execute([]string{"help"}, nil, "0.0.4", nil, strings.NewReader(""), &out, &errOut, false)
	if code != 0 || !strings.Contains(out.String(), "start") || !strings.Contains(out.String(), "update") {
		t.Errorf("help output = %q code=%d", out.String(), code)
	}
	out.Reset()
	code = execute([]string{"bogus"}, nil, "0.0.4", nil, strings.NewReader(""), &out, &errOut, false)
	if code != 2 {
		t.Errorf("unknown command exit = %d, want 2", code)
	}
}

func TestServiceLifecycle(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("detached test helper uses SIGTERM")
	}
	dir := t.TempDir()
	configPath := filepath.Join(dir, "jotxt.conf")
	dataDir := filepath.Join(dir, "data")
	port := freePort(t)
	cfg := Config{
		Language:   LangEN,
		DataDir:    dataDir,
		Port:       port,
		Region:     "GLOBAL",
		Accelerate: false,
		Mirror:     DefaultMirror,
	}
	if err := SaveConfig(configPath, cfg); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JOTXT_TEST_HELPER_SERVER", "1")
	t.Setenv("JOTXT_CONFIG", "")
	t.Setenv("JOTXT_ADDR", "")
	t.Setenv("JOTXT_DATA_DIR", "")
	t.Setenv("JOTXT_DB", "")

	run := func(args ...string) (int, string, string) {
		var out, errOut strings.Builder
		code := execute(args, nil, "0.0.4", nil, strings.NewReader(""), &out, &errOut, false)
		return code, out.String(), errOut.String()
	}
	t.Cleanup(func() {
		if info, alive := serviceStatus(dataDir); alive {
			_ = platform.StopProcess(info.PID)
		}
	})

	code, out, errOut := run("status", "-config", configPath)
	if code != 0 {
		t.Fatalf("status exit=%d err=%s", code, errOut)
	}
	if !strings.Contains(out, "JOTXT 0.0.4: stopped") {
		t.Errorf("initial status output:\n%s", out)
	}

	code, out, errOut = run("start", "-config", configPath)
	if code != 0 {
		t.Fatalf("start exit=%d out=%s err=%s", code, out, errOut)
	}
	wantURL := "http://127.0.0.1:" + itoa(port) + "/"
	if !strings.Contains(out, wantURL) {
		t.Errorf("start output missing URL %s:\n%s", wantURL, out)
	}
	info, alive := serviceStatus(dataDir)
	if !alive || info.PID <= 0 {
		t.Fatalf("service not running after start: %+v", info)
	}
	if info.URL != wantURL {
		t.Errorf("pid info URL = %q, want %q", info.URL, wantURL)
	}
	// Starting again reports already running.
	code, out, errOut = run("start", "-config", configPath)
	if code != 0 || !strings.Contains(out, "already running") {
		t.Errorf("second start code=%d out=%s err=%s", code, out, errOut)
	}

	code, out, errOut = run("status", "-config", configPath)
	if code != 0 || !strings.Contains(out, "running") || !strings.Contains(out, wantURL) || !strings.Contains(out, "PID:") {
		t.Errorf("running status code=%d out=%s err=%s", code, out, errOut)
	}

	code, out, errOut = run("stop", "-config", configPath)
	if code != 0 {
		t.Fatalf("stop exit=%d out=%s err=%s", code, out, errOut)
	}
	if !strings.Contains(out, "stopped") {
		t.Errorf("stop output:\n%s", out)
	}
	if _, alive := serviceStatus(dataDir); alive {
		t.Error("service still alive after stop")
	}

	code, out, errOut = run("stop", "-config", configPath)
	if code != 0 || !strings.Contains(out, "not running") {
		t.Errorf("second stop code=%d out=%s err=%s", code, out, errOut)
	}
}

func TestStopProcessFromPIDFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell process")
	}
	dir := t.TempDir()
	dataDir := filepath.Join(dir, "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Spawn a long-running process with the test's own executable? Use sleep.
	exe := "/bin/sleep"
	if _, err := os.Stat(exe); err != nil {
		t.Skip("no /bin/sleep")
	}
	cmd := exec.Command(exe, "30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		<-done
	})
	if err := writeServiceInfo(dataDir, serviceInfo{PID: cmd.Process.Pid, URL: "http://127.0.0.1:1/"}); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(dir, "jotxt.conf")
	if err := SaveConfig(configPath, Config{Language: LangEN, DataDir: dataDir, Port: 1, Region: "GLOBAL"}); err != nil {
		t.Fatal(err)
	}
	var out, errOut strings.Builder
	code := execute([]string{"stop", "-config", configPath}, nil, "0.0.4", nil, strings.NewReader(""), &out, &errOut, true)
	if code != 0 {
		t.Fatalf("stop exit=%d out=%s err=%s", code, out.String(), errOut.String())
	}
	if _, alive := serviceStatus(dataDir); alive {
		t.Error("process still alive after stop")
	}
}

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	return port
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
