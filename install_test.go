package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/parseai-yt/tokenhog/internal/engine"
)

type sandbox struct {
	claude, config, bin, settings string
}

func newSandbox(t *testing.T, settings string) sandbox {
	t.Helper()
	root := t.TempDir()
	s := sandbox{
		claude: filepath.Join(root, "claude"),
		config: filepath.Join(root, "config"),
		bin:    filepath.Join(root, "bin"),
	}
	s.settings = filepath.Join(s.claude, "settings.json")
	t.Setenv("HOME", root)
	t.Setenv("CLAUDE_CONFIG_DIR", s.claude)
	t.Setenv("XDG_CONFIG_HOME", s.config)
	t.Setenv("TOKENHOG_INSTALL_DIR", s.bin)
	if settings != "" {
		os.MkdirAll(s.claude, 0o755)
		if err := os.WriteFile(s.settings, []byte(settings), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func (s sandbox) statusCommand(t *testing.T) string {
	t.Helper()
	doc, err := os.ReadFile(s.settings)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := engine.GetKey(doc, "statusLine")
	if err != nil {
		t.Fatal(err)
	}
	if raw == nil {
		return ""
	}
	var v struct{ Command string }
	json.Unmarshal(raw, &v)
	return v.Command
}

func TestInstallThenUninstallPutsBackTheOldLine(t *testing.T) {
	s := newSandbox(t, `{"model": "opus", "statusLine": {"type": "command", "command": "~/mine.sh"}}`)
	if err := install("", false); err != nil {
		t.Fatal(err)
	}
	if got, want := s.statusCommand(t), filepath.Join(s.bin, "tokenhog"); got != want {
		t.Fatalf("after install statusLine runs %q, want %q", got, want)
	}
	if _, err := os.Stat(filepath.Join(s.bin, "tokenhog")); err != nil {
		t.Fatal("the program was not installed:", err)
	}
	cfg, err := loadConfig()
	if err != nil || cfg.Keep != "~/mine.sh" {
		t.Fatalf("kept line = %q, %v", cfg.Keep, err)
	}
	if err := uninstall(); err != nil {
		t.Fatal(err)
	}
	if got := s.statusCommand(t); got != "~/mine.sh" {
		t.Fatalf("after uninstall statusLine runs %q, want the old line back", got)
	}
	doc, _ := os.ReadFile(s.settings)
	if !strings.Contains(string(doc), `"model": "opus"`) {
		t.Fatalf("other settings were lost: %s", doc)
	}
}

func TestReplaceShowsOnlyTokenhog(t *testing.T) {
	newSandbox(t, `{"statusLine": {"type": "command", "command": "~/mine.sh"}}`)
	if err := install("", true); err != nil {
		t.Fatal(err)
	}
	cfg, _ := loadConfig()
	if cfg.Keep != "" {
		t.Fatalf("--replace kept %q", cfg.Keep)
	}
}

func TestUninstallLeavesAChangedLineAlone(t *testing.T) {
	s := newSandbox(t, `{"statusLine": {"type": "command", "command": "~/mine.sh"}}`)
	if err := install("", false); err != nil {
		t.Fatal(err)
	}
	doc, _ := os.ReadFile(s.settings)
	doc, _, _ = engine.SetKey(doc, "statusLine", []byte(`{"type": "command", "command": "~/newer.sh"}`))
	os.WriteFile(s.settings, doc, 0o600)
	if err := uninstall(); err == nil {
		t.Fatal("uninstall replaced a status line the user chose after installing")
	}
	if got := s.statusCommand(t); got != "~/newer.sh" {
		t.Fatalf("statusLine runs %q, want the user's newer line untouched", got)
	}
}

func TestReinstallWithoutALineForgetsAnOldOne(t *testing.T) {
	s := newSandbox(t, `{"statusLine": {"type": "command", "command": "~/mine.sh"}}`)
	if err := install("", false); err != nil {
		t.Fatal(err)
	}
	if err := uninstall(); err != nil {
		t.Fatal(err)
	}
	doc, _ := os.ReadFile(s.settings)
	doc, _ = engine.DeleteKey(doc, "statusLine")
	os.WriteFile(s.settings, doc, 0o600)
	if err := install("", false); err != nil {
		t.Fatal(err)
	}
	if err := uninstall(); err != nil {
		t.Fatal(err)
	}
	if got := s.statusCommand(t); got != "" {
		t.Fatalf("uninstall brought back %q, a line the user had already removed", got)
	}
}

func TestInstallKeepsASymlinkedSettingsFile(t *testing.T) {
	s := newSandbox(t, "")
	dotfiles := filepath.Join(t.TempDir(), "settings.json")
	os.WriteFile(dotfiles, []byte(`{"model": "opus"}`), 0o644)
	os.MkdirAll(s.claude, 0o755)
	if err := os.Symlink(dotfiles, s.settings); err != nil {
		t.Fatal(err)
	}
	if err := install("", false); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(s.settings)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("settings.json is no longer a symlink")
	}
	doc, _ := os.ReadFile(dotfiles)
	if !strings.Contains(string(doc), "tokenhog") {
		t.Fatalf("the linked file was not updated: %s", doc)
	}
}

func TestBrokenSettingsChangeNothing(t *testing.T) {
	s := newSandbox(t, `{"model": `)
	if err := install("", false); err == nil || !strings.Contains(err.Error(), "Nothing was changed") {
		t.Fatalf("install on broken settings: %v", err)
	}
	if _, err := os.Stat(filepath.Join(s.bin, "tokenhog")); !os.IsNotExist(err) {
		t.Fatal("the program was installed although the settings could not be edited")
	}
	doc, _ := os.ReadFile(s.settings)
	if string(doc) != `{"model": ` {
		t.Fatal("broken settings were changed")
	}
}

func TestFreshInstallWithNoSettingsFile(t *testing.T) {
	s := newSandbox(t, "")
	if err := install("", false); err != nil {
		t.Fatal(err)
	}
	if got := s.statusCommand(t); got != filepath.Join(s.bin, "tokenhog") {
		t.Fatalf("statusLine runs %q", got)
	}
	if err := uninstall(); err != nil {
		t.Fatal(err)
	}
	if got := s.statusCommand(t); got != "" {
		t.Fatalf("after uninstall statusLine runs %q, want none", got)
	}
}

func TestRunsTokenhog(t *testing.T) {
	target := "/home/u/.local/bin/tokenhog"
	if !runsTokenhog(json.RawMessage(`{"command": "'/home/u/my bin/tokenhog'"}`), "/home/u/my bin/tokenhog") {
		t.Error("an install path with a space was not recognised")
	}
	for cmd, want := range map[string]bool{
		target:                       true,
		"/opt/tokenhog/bin/tokenhog": true,
		"~/bin/tokenhog-wrapper.sh":  false,
		"~/.claude/statusline.sh":    false,
		"sh -c 'tokenhog | head -1'": false,
	} {
		raw, _ := json.Marshal(map[string]string{"command": cmd})
		if got := runsTokenhog(raw, target); got != want {
			t.Errorf("runsTokenhog(%q) = %v, want %v", cmd, got, want)
		}
	}
}

func TestKeptLineTimeoutStopsBackgroundChildren(t *testing.T) {
	start := time.Now()
	k := runKept("sleep 10 & echo hi", nil)
	if took := time.Since(start); took > 4*time.Second {
		t.Fatalf("a kept line with a background child held the status line for %s", took)
	}
	_ = k
	start = time.Now()
	k = runKept("sleep 10 | cat", nil)
	if took := time.Since(start); took > 4*time.Second || k.err == nil {
		t.Fatalf("a slow pipeline took %s, err %v", took, k.err)
	}
}

func TestInstallPathWithASpaceIsQuotedAndRecognised(t *testing.T) {
	s := newSandbox(t, `{"statusLine": {"type": "command", "command": "~/mine.sh"}}`)
	s.bin = filepath.Join(t.TempDir(), "my bin")
	t.Setenv("TOKENHOG_INSTALL_DIR", s.bin)
	for i := 0; i < 2; i++ {
		if err := install("", false); err != nil {
			t.Fatal(err)
		}
	}
	if got, want := s.statusCommand(t), "'"+filepath.Join(s.bin, "tokenhog")+"'"; got != want {
		t.Fatalf("statusLine runs %q, want %q", got, want)
	}
	cfg, _ := loadConfig()
	if cfg.Keep != "~/mine.sh" {
		t.Fatalf("a second install kept %q, want the user's own line", cfg.Keep)
	}
}
