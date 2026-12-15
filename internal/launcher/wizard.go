package launcher

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"

	"jotxt/internal/platform"
)

// WizardOptions controls the interactive first-run setup.
type WizardOptions struct {
	Input          io.Reader
	Output         io.Writer
	ConfigPath     string
	Existing       Config
	HasExisting    bool
	Detect         func() string
	RedirectOnDone bool
}

// SaveAndApply validates cfg, creates the data folder, writes jotxt.conf, and
// creates the Windows desktop shortcut when running on Windows. It returns the
// shortcut path (empty outside Windows).
func SaveAndApply(cfg Config, path string) (string, error) {
	cfg.Normalize()
	if strings.TrimSpace(cfg.DataDir) == "" {
		return "", errors.New("data folder cannot be empty")
	}
	if cfg.Port < 1 || cfg.Port > 65535 {
		return "", fmt.Errorf("port must be between 1 and 65535")
	}
	if cfg.Mirror == "" {
		cfg.Mirror = DefaultMirror
	}
	if err := os.MkdirAll(cfg.DataDir, 0o750); err != nil {
		return "", fmt.Errorf("create data folder: %w", err)
	}
	if err := SaveConfig(path, cfg); err != nil {
		return "", fmt.Errorf("save config: %w", err)
	}
	if runtime.GOOS == "windows" {
		if shortcut, err := platform.CreateDesktopShortcut(LocalURL(":" + strconv.Itoa(cfg.Port))); err == nil && shortcut != "" {
			return shortcut, nil
		}
	}
	return "", nil
}

// RunTerminalWizard asks for the language first, then runs the rest of the
// setup guide in that language.
func RunTerminalWizard(opts WizardOptions) (Config, error) {
	if opts.Input == nil {
		opts.Input = os.Stdin
	}
	if opts.Output == nil {
		opts.Output = os.Stdout
	}
	if opts.Detect == nil {
		opts.Detect = DetectRegion
	}
	reader := bufio.NewReader(opts.Input)
	out := opts.Output

	defaults := BaseConfig()
	if opts.HasExisting {
		defaults = opts.Existing
		defaults.Normalize()
	}
	if strings.TrimSpace(defaults.Language) == "" {
		defaults.Language = DetectLanguage()
	}

	// Language is always the very first question.
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Select language / 选择语言 / 選擇語言 / 言語を選択 / 언어 선택")
	for i, option := range languageOptions {
		marker := " "
		if option.ID == defaults.Language {
			marker = "*"
		}
		fmt.Fprintf(out, "  %s %d) %s\n", marker, i+1, option.Label)
	}
	defaultChoice := 1
	for i, option := range languageOptions {
		if option.ID == defaults.Language {
			defaultChoice = i + 1
			break
		}
	}
	choice, err := askLine(reader, out, fmt.Sprintf("> [%d]: ", defaultChoice))
	if err != nil && !errors.Is(err, io.EOF) {
		return Config{}, err
	}
	lang := defaults.Language
	if choice != "" {
		if n, convErr := strconv.Atoi(choice); convErr == nil && n >= 1 && n <= len(languageOptions) {
			lang = languageOptions[n-1].ID
		}
	}
	defaults.Language = lang

	fmt.Fprintln(out)
	fmt.Fprintf(out, "=== %s ===\n", text(lang, "wizard.title"))
	fmt.Fprintf(out, text(lang, "wizard.noConfig")+"\n\n", opts.ConfigPath)

	// Data folder.
	dataDefault := strings.TrimSpace(defaults.DataDir)
	if dataDefault == "" {
		dataDefault = DefaultDataDir()
	}
	var dataDir string
	for {
		v, readErr := askLine(reader, out, fmt.Sprintf("%s [%s]: ", text(lang, "wizard.dataDir"), dataDefault))
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return Config{}, readErr
		}
		v = normalizePath(v)
		if v == "" {
			v = dataDefault
		}
		if strings.TrimSpace(v) == "" {
			fmt.Fprintln(out, text(lang, "wizard.invalidDir"))
			if errors.Is(readErr, io.EOF) {
				return Config{}, errors.New(text(lang, "wizard.invalidDir"))
			}
			continue
		}
		dataDir = v
		break
	}

	// Port.
	var port int
	for {
		v, readErr := askLine(reader, out, fmt.Sprintf("%s [%d]: ", text(lang, "wizard.port"), defaults.Port))
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return Config{}, readErr
		}
		if v == "" {
			port = defaults.Port
			break
		}
		p, convErr := strconv.Atoi(v)
		if convErr != nil || p < 1 || p > 65535 {
			fmt.Fprintln(out, text(lang, "wizard.invalidPort"))
			if errors.Is(readErr, io.EOF) {
				return Config{}, errors.New(text(lang, "wizard.invalidPort"))
			}
			continue
		}
		port = p
		break
	}

	// Region and acceleration.
	fmt.Fprintln(out, text(lang, "wizard.regionCheck"))
	region := opts.Detect()
	if region != "CN" {
		region = "GLOBAL"
	}
	if region == "CN" {
		fmt.Fprintln(out, text(lang, "wizard.regionCN"))
	} else {
		fmt.Fprintln(out, text(lang, "wizard.regionOther"))
	}
	accelerate := false
	if region == "CN" {
		accDefault := true
		if opts.HasExisting {
			accDefault = defaults.Accelerate
		}
		v, readErr := askLine(reader, out, text(lang, "wizard.accelerate"))
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return Config{}, readErr
		}
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "n", "no", "false", "0", "off":
			accelerate = false
		case "":
			accelerate = accDefault
		default:
			accelerate = true
		}
	}

	cfg := defaults
	cfg.Language = lang
	cfg.DataDir = dataDir
	cfg.Port = port
	cfg.Region = region
	cfg.Accelerate = accelerate && region == "CN"
	if strings.TrimSpace(cfg.Mirror) == "" {
		cfg.Mirror = DefaultMirror
	}
	cfg.Normalize()

	shortcut, err := SaveAndApply(cfg, opts.ConfigPath)
	if err != nil {
		return Config{}, err
	}
	fmt.Fprintln(out)
	fmt.Fprintf(out, "%s\n", textf(lang, "wizard.createdDir", cfg.DataDir))
	fmt.Fprintf(out, "%s\n", textf(lang, "wizard.saved", opts.ConfigPath))
	if shortcut != "" {
		fmt.Fprintf(out, "%s\n", textf(lang, "wizard.shortcut", shortcut))
	}
	return cfg, nil
}

func askLine(reader *bufio.Reader, out io.Writer, prompt string) (string, error) {
	fmt.Fprint(out, prompt)
	line, err := reader.ReadString('\n')
	if err != nil && len(line) == 0 {
		return "", err
	}
	return strings.TrimSpace(strings.TrimRight(line, "\r\n")), err
}
