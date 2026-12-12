package pluginhost

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, name, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestListAndAsset(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "hello", "plugin.json"), `{
		"id": "hello", "name": "Hello", "version": "1.2.3",
		"main": "plugin.js", "styles": ["plugin.css"],
		"permissions": ["commands", "ui"]
	}`)
	writeFile(t, filepath.Join(root, "hello", "plugin.js"), "console.log('hi')")
	writeFile(t, filepath.Join(root, "hello", "plugin.css"), ".hello{}")
	writeFile(t, filepath.Join(root, "hello", "assets", "icon.svg"), "<svg/>")
	writeFile(t, filepath.Join(root, "bad", "plugin.json"), `{"id": "wrong", "name": "Bad"}`)

	host := New(root)
	plugins, err := host.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(plugins) != 2 {
		t.Fatalf("expected 2 plugins, got %d", len(plugins))
	}
	var hello, bad Plugin
	for _, plugin := range plugins {
		switch plugin.ID {
		case "hello":
			hello = plugin
		case "bad":
			bad = plugin
		}
	}
	if hello.Name != "Hello" || hello.Main != "plugin.js" || hello.Error != "" {
		t.Fatalf("unexpected plugin: %#v", hello)
	}
	if bad.Error == "" {
		t.Fatal("mismatched manifest id should be reported")
	}

	full, err := host.Asset("hello", "assets/icon.svg")
	if err != nil || filepath.Base(full) != "icon.svg" {
		t.Fatalf("asset lookup failed: %v %s", err, full)
	}
	for _, name := range []string{"../bad/plugin.json", "/etc/passwd", ".hidden", "assets/../../bad/plugin.json"} {
		if _, err := host.Asset("hello", name); err == nil {
			t.Fatalf("unsafe asset path accepted: %s", name)
		}
	}
	if _, err := host.Get("nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing plugin should be not found, got %v", err)
	}
}

func TestSymlinkEscapeRejected(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "hello", "plugin.json"), `{"id":"hello","name":"Hello"}`)
	writeFile(t, filepath.Join(root, "hello", "plugin.js"), "console.log('hi')")
	outside := filepath.Join(t.TempDir(), "secret.txt")
	writeFile(t, outside, "secret")
	if err := os.Symlink(outside, filepath.Join(root, "hello", "secret.txt")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	host := New(root)
	if _, err := host.Asset("hello", "secret.txt"); err == nil {
		t.Fatal("symlink escape was served")
	}
}
