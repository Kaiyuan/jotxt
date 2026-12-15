package launcher

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"jotxt/internal/platform"
)

const (
	DefaultPort   = 58680
	DefaultMirror = "https://ghfast.top/https://github.com"
	DefaultRepo   = "Kaiyuan/jotxt"
)

// Config is the persisted user configuration in ~/jotxt.conf.
type Config struct {
	Language   string
	DataDir    string
	Port       int
	Region     string // CN or GLOBAL
	Accelerate bool
	Mirror     string
}

// RuntimeConfig is the effective configuration used by the server process.
type RuntimeConfig struct {
	DataDir        string
	Addr           string
	DBPath         string
	TrustProxy     bool
	AllowPrivateAI bool

	Language   string
	Port       int
	Region     string
	Accelerate bool
	Mirror     string

	ConfigPath string
	Configured bool
}

func (r RuntimeConfig) URL() string {
	return LocalURL(r.Addr)
}

func (r RuntimeConfig) ListenPort() int {
	if _, port, err := net.SplitHostPort(r.Addr); err == nil {
		if p, err := strconv.Atoi(port); err == nil {
			return p
		}
	}
	return r.Port
}

// LocalURL converts a listen address such as :58680 or 0.0.0.0:58680 into a
// browser URL suitable for the local machine.
func LocalURL(addr string) string {
	addr = strings.TrimSpace(addr)
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "http://127.0.0.1:" + strconv.Itoa(DefaultPort) + "/"
	}
	n, convErr := strconv.Atoi(port)
	if convErr != nil || n < 1 || n > 65535 {
		return "http://127.0.0.1:" + strconv.Itoa(DefaultPort) + "/"
	}
	if host == "" || host == "0.0.0.0" || host == "::" || host == "[::]" {
		host = "127.0.0.1"
	}
	u := url.URL{Scheme: "http", Host: net.JoinHostPort(host, port), Path: "/"}
	return u.String()
}

// ConfigPath returns the path to ~/jotxt.conf unless JOTXT_CONFIG overrides it.
func ConfigPath() string {
	if custom := strings.TrimSpace(os.Getenv("JOTXT_CONFIG")); custom != "" {
		return custom
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "jotxt.conf"
	}
	return filepath.Join(home, "jotxt.conf")
}

// DefaultDataDir is the guided default: <Documents>/jotxt.
func DefaultDataDir() string {
	docs, err := platform.DocumentsDir()
	if err != nil || strings.TrimSpace(docs) == "" {
		if home, homeErr := os.UserHomeDir(); homeErr == nil && home != "" {
			docs = filepath.Join(home, "Documents")
		} else {
			docs = "."
		}
	}
	return filepath.Join(docs, "jotxt")
}

// BaseConfig returns defaults that do not require network access.
func BaseConfig() Config {
	region := normalizeRegion(os.Getenv("JOTXT_REGION"))
	if region == "" {
		region = "GLOBAL"
	}
	cfg := Config{
		Language:   DetectLanguage(),
		DataDir:    DefaultDataDir(),
		Port:       DefaultPort,
		Region:     region,
		Accelerate: region == "CN",
		Mirror:     DefaultMirror,
	}
	// Installers seed the interactive wizard defaults through the same
	// environment variables the server accepts as runtime overrides.
	if v := strings.TrimSpace(os.Getenv("JOTXT_DATA_DIR")); v != "" {
		cfg.DataDir = normalizePath(v)
	}
	if v := strings.TrimSpace(os.Getenv("JOTXT_ADDR")); v != "" {
		if _, portStr, err := net.SplitHostPort(v); err == nil {
			if port, convErr := strconv.Atoi(portStr); convErr == nil && port >= 1 && port <= 65535 {
				cfg.Port = port
			}
		}
	}
	return cfg
}

// DefaultConfig returns the wizard defaults, including automatic region
// detection (with JOTXT_REGION override).
func DefaultConfig() Config {
	cfg := BaseConfig()
	region := DetectRegion()
	if region != "CN" {
		region = "GLOBAL"
	}
	cfg.Region = region
	cfg.Accelerate = region == "CN"
	return cfg
}

// FallbackConfig is used by non-interactive invocations (Docker, tests, CI)
// when no jotxt.conf exists. It keeps the historical ./data default.
func FallbackConfig() Config {
	cfg := BaseConfig()
	cfg.DataDir = "./data"
	return cfg
}

func (c *Config) Normalize() {
	c.Language = NormalizeLanguage(c.Language)
	if c.Language == "" {
		c.Language = DetectLanguage()
	}
	c.DataDir = normalizePath(c.DataDir)
	if c.DataDir == "" {
		c.DataDir = DefaultDataDir()
	}
	if c.Port == 0 {
		c.Port = DefaultPort
	}
	c.Region = normalizeRegion(c.Region)
	if c.Region == "" {
		c.Region = "GLOBAL"
	}
	if strings.TrimSpace(c.Mirror) == "" {
		c.Mirror = DefaultMirror
	}
	c.Mirror = strings.TrimRight(strings.TrimSpace(c.Mirror), "/")
}

func normalizePath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			if p == "~" {
				p = home
			} else {
				p = filepath.Join(home, p[2:])
			}
		}
	}
	return filepath.Clean(p)
}

func normalizeRegion(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "cn", "china", "zh", "zh-cn", "mainland", "true", "1":
		return "CN"
	case "global", "intl", "international", "false", "0":
		return "GLOBAL"
	}
	return ""
}

// LoadConfig reads path. The bool reports whether the file existed.
func LoadConfig(path string) (Config, bool, error) {
	cfg := BaseConfig()
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, false, nil
		}
		return cfg, false, err
	}
	// Keep wizard defaults for omitted keys while parsing the file.
	parsed := map[string]string{}
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(scanner.Text(), "\ufeff"))
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		parsed[strings.ToLower(strings.TrimSpace(key))] = strings.TrimSpace(value)
	}
	if err := scanner.Err(); err != nil {
		return cfg, true, err
	}
	if v := parsed["language"]; v != "" {
		if lang := NormalizeLanguage(v); lang != "" {
			cfg.Language = lang
		}
	}
	if v := parsed["data_dir"]; v != "" {
		cfg.DataDir = normalizePath(v)
	} else if v := parsed["datadir"]; v != "" {
		cfg.DataDir = normalizePath(v)
	}
	if v := parsed["port"]; v != "" {
		if p, err := strconv.Atoi(v); err == nil && p >= 1 && p <= 65535 {
			cfg.Port = p
		}
	}
	if v := parsed["region"]; v != "" {
		if r := normalizeRegion(v); r != "" {
			cfg.Region = r
		}
	}
	if v, ok := parsed["accelerate"]; ok {
		cfg.Accelerate = parseBool(v)
	}
	if v := parsed["mirror"]; v != "" {
		cfg.Mirror = strings.TrimRight(v, "/")
	}
	cfg.Normalize()
	return cfg, true, nil
}

// SaveConfig writes cfg atomically as UTF-8 without BOM, readable only by the
// current user.
func SaveConfig(path string, cfg Config) error {
	cfg.Normalize()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString("# JOTXT configuration\n")
	fmt.Fprintf(&b, "language=%s\n", cfg.Language)
	fmt.Fprintf(&b, "data_dir=%s\n", cfg.DataDir)
	fmt.Fprintf(&b, "port=%d\n", cfg.Port)
	fmt.Fprintf(&b, "region=%s\n", cfg.Region)
	fmt.Fprintf(&b, "accelerate=%t\n", cfg.Accelerate)
	fmt.Fprintf(&b, "mirror=%s\n", cfg.Mirror)
	tmp, err := os.CreateTemp(filepath.Dir(path), ".jotxt.conf-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.WriteString(b.String()); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o600); err != nil && runtime.GOOS != "windows" {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		_ = os.Remove(path)
	}
	return os.Rename(tmpName, path)
}

func parseBool(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "y", "on", "cn", "enabled":
		return true
	}
	return false
}

func envBool(key string) bool {
	return parseBool(os.Getenv(key))
}

// ResolveRuntime combines the config file with environment variables and
// explicit legacy flags. Precedence: flags > environment > config.
func ResolveRuntime(cfg Config, configPath string, configured bool, flagAddr, flagDB string) RuntimeConfig {
	cfg.Normalize()
	dataDir := cfg.DataDir
	if v := strings.TrimSpace(os.Getenv("JOTXT_DATA_DIR")); v != "" {
		dataDir = normalizePath(v)
	}
	addr := ":" + strconv.Itoa(cfg.Port)
	if v := strings.TrimSpace(os.Getenv("JOTXT_ADDR")); v != "" {
		addr = v
	}
	if strings.TrimSpace(flagAddr) != "" {
		addr = strings.TrimSpace(flagAddr)
	}
	dbPath := filepath.Join(dataDir, "jotxt.db")
	if v := strings.TrimSpace(os.Getenv("JOTXT_DB")); v != "" {
		dbPath = v
	}
	if strings.TrimSpace(flagDB) != "" {
		dbPath = strings.TrimSpace(flagDB)
	}
	return RuntimeConfig{
		DataDir:        dataDir,
		Addr:           addr,
		DBPath:         dbPath,
		TrustProxy:     envBool("JOTXT_TRUST_PROXY"),
		AllowPrivateAI: envBool("JOTXT_ALLOW_PRIVATE_AI"),
		Language:       cfg.Language,
		Port:           cfg.Port,
		Region:         cfg.Region,
		Accelerate:     cfg.Accelerate,
		Mirror:         cfg.Mirror,
		ConfigPath:     configPath,
		Configured:     configured,
	}
}
