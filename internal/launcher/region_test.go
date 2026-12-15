package launcher

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestDetectRegionEnvOverride(t *testing.T) {
	t.Setenv("JOTXT_REGION", "CN")
	if got := DetectRegion(); got != "CN" {
		t.Errorf("DetectRegion() = %q, want CN", got)
	}
	t.Setenv("JOTXT_REGION", "global")
	if got := DetectRegion(); got != "GLOBAL" {
		t.Errorf("DetectRegion() = %q, want GLOBAL", got)
	}
}

func TestRegionFromCountry(t *testing.T) {
	cases := map[string]string{
		"CN":  "CN",
		"cn":  "CN",
		"US":  "GLOBAL",
		"JP":  "GLOBAL",
		"":    "",
		"CHN": "",
	}
	for input, want := range cases {
		if got := regionFromCountry(input); got != want {
			t.Errorf("regionFromCountry(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestDetectRegionLocal(t *testing.T) {
	t.Setenv("TZ", "Asia/Shanghai")
	t.Setenv("LANG", "C")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	if got := detectRegionLocal(); got != "CN" {
		t.Errorf("Asia/Shanghai = %q, want CN", got)
	}
	t.Setenv("TZ", "America/New_York")
	t.Setenv("LANG", "en_US.UTF-8")
	if got := detectRegionLocal(); got != "GLOBAL" {
		t.Errorf("America/New_York = %q, want GLOBAL", got)
	}
	t.Setenv("TZ", "UTC")
	t.Setenv("LANG", "zh_CN.UTF-8")
	if got := detectRegionLocal(); got != "CN" {
		t.Errorf("zh_CN locale = %q, want CN", got)
	}
}

func TestWizardUsesExistingValuesOnReinit(t *testing.T) {
	dir := t.TempDir()
	cfgPath := dir + "/jotxt.conf"
	dataDir := dir + "/existing"
	var out bytes.Buffer
	cfg, err := RunTerminalWizard(WizardOptions{
		Input:       strings.NewReader("\n\n\n\n\n"),
		Output:      &out,
		ConfigPath:  cfgPath,
		Existing:    Config{Language: LangKo, DataDir: dataDir, Port: 55000, Region: "CN", Accelerate: false, Mirror: DefaultMirror},
		HasExisting: true,
		Detect:      func() string { return "CN" },
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Language != LangKo || cfg.DataDir != dataDir || cfg.Port != 55000 || cfg.Accelerate {
		t.Errorf("re-init did not keep defaults: %+v", cfg)
	}
	if _, err := os.Stat(dataDir); err != nil {
		t.Errorf("data dir missing: %v", err)
	}
	if !strings.Contains(out.String(), "JOTXT 첫 실행 설정") {
		t.Errorf("re-init did not use existing language:\n%s", out.String())
	}
}
