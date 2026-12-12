// Command tokenhog is a status line for Claude Code: room left, limit left,
// what the session is doing, what costs the most, and what is going wrong.
package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/parseai-yt/tokenhog/catalog"
	"github.com/parseai-yt/tokenhog/internal/engine"
)

var version = "dev"

const defaultSite = "https://parseai-yt.github.io/tokenhog"

const help = `tokenhog, a status line for Claude Code

  tokenhog install [CODE]   install, with the settings CODE from the website if given.
                             An existing status line is kept as the first row.
                             Add --replace to show only tokenhog
  tokenhog set KEY VALUE    change one setting, e.g. tokenhog set theme neon
  tokenhog config           show your settings and a link to edit them on the website
  tokenhog preview          show every theme with sample data
  tokenhog top [FILE]       what cost the most in the latest session, or in FILE
  tokenhog uninstall        put back the status line you had before
  tokenhog version

Claude Code runs plain "tokenhog" itself, with the session on standard input.
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "tokenhog:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		if info, err := os.Stdin.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
			fmt.Print(help)
			return nil
		}
		statusLine(os.Stdin, os.Stdout)
		return nil
	}
	switch args[0] {
	case "install":
		code, replace := "", false
		for _, a := range args[1:] {
			if a == "--replace" {
				replace = true
			} else {
				code = a
			}
		}
		return install(code, replace)
	case "uninstall":
		return uninstall()
	case "set":
		if len(args) != 3 {
			return errors.New("usage: tokenhog set KEY VALUE, keys: theme style bar shimmer color parts bar_cells warn_at alert_at")
		}
		return set(args[1], args[2])
	case "config":
		return showConfig()
	case "preview":
		return preview()
	case "top":
		path := ""
		if len(args) > 1 {
			path = args[1]
		}
		return top(path)
	case "demo-ansi":
		return demoANSI(args[1:])
	case "version", "--version", "-v":
		fmt.Println("tokenhog", version)
		return nil
	case "help", "--help", "-h":
		fmt.Print(help)
		return nil
	}
	return fmt.Errorf("unknown command %q\n\n%s", args[0], help)
}

// statusLine never fails outright: whatever goes wrong is printed as the line,
// so it shows up where the user is looking.
func statusLine(r io.Reader, w io.Writer) {
	cfg, err := loadConfig()
	if err != nil {
		fmt.Fprintf(w, "tokenhog: %v · run tokenhog config\n", err)
		return
	}
	raw, err := io.ReadAll(r)
	if err != nil {
		fmt.Fprintf(w, "tokenhog: could not read Claude Code's input: %v\n", err)
		return
	}
	var kept chan keptLine
	if cfg.Keep != "" {
		kept = make(chan keptLine, 1)
		go func() { kept <- runKept(cfg.Keep, raw) }()
	}
	var in engine.Input
	if err := json.Unmarshal(raw, &in); err != nil {
		fmt.Fprintf(w, "tokenhog: could not read Claude Code's input: %v\n", err)
		return
	}
	now := time.Now()
	var st *engine.State
	var saveErr error
	if in.TranscriptPath != "" {
		s, se, err := engine.LoadSession(in.TranscriptPath)
		switch {
		case err == nil:
			st, saveErr = s, se
		case errors.Is(err, fs.ErrNotExist):
			// a brand new session has no transcript file yet
		default:
			fmt.Fprintf(w, "tokenhog: could not read the session: %v\n", err)
			return
		}
	}
	dir := in.Workspace.CurrentDir
	if dir == "" {
		dir = in.Cwd
	}
	branch := ""
	if slices.Contains(cfg.Parts, "branch") && dir != "" {
		branch = engine.Branch(dir)
	}
	v := engine.Build(in, st, now, cfg, branch)
	if saveErr != nil {
		v.Problems = append(v.Problems, engine.Problem{Level: "warn", Text: "⚠ tokenhog cannot save its cache: " + saveErr.Error()})
	}
	width := 0
	if n, err := strconv.Atoi(os.Getenv("COLUMNS")); err == nil && n > 10 {
		width = n - 4
	}
	if kept != nil {
		k := <-kept
		if k.err != nil {
			v.Problems = append(v.Problems, engine.Problem{Level: "warn", Text: "⚠ your other status line failed: " + k.err.Error()})
		}
		if k.out != "" {
			fmt.Fprintln(w, k.out)
		}
	}
	p := engine.NewPainter(cfg, engine.TrueColorTerminal(cfg.Color), shimmerPhase(cfg, now))
	fmt.Fprintln(w, engine.Render(v, p, width))
}

type keptLine struct {
	out string
	err error
}

// runKept runs the status line the user had before, with the same input.
func runKept(command string, input []byte) keptLine {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd", "/c", command)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", command)
	}
	cmd.Stdin = bytes.NewReader(input)
	out, err := cmd.Output()
	if ctx.Err() != nil {
		err = errors.New("took longer than 2s")
	}
	return keptLine{strings.TrimRight(string(out), "\n"), err}
}

func shimmerPhase(cfg catalog.Config, now time.Time) float64 {
	if !cfg.Shimmer {
		return 0
	}
	return float64(now.UnixMilli()%4000) / 4000
}

func configDir() (string, error) {
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "tokenhog"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "tokenhog"), nil
}

func configPath() (string, error) {
	dir, err := configDir()
	return filepath.Join(dir, "config.json"), err
}

func loadConfig() (catalog.Config, error) {
	cfg := catalog.C.Defaults
	path, err := configPath()
	if err != nil {
		return cfg, err
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	if err := decodeConfig(b, &cfg); err != nil {
		return cfg, fmt.Errorf("%s: %w", path, err)
	}
	return cfg, nil
}

func decodeConfig(b []byte, cfg *catalog.Config) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(cfg); err != nil {
		return err
	}
	return catalog.C.Validate(*cfg)
}

func saveConfig(cfg catalog.Config) (string, error) {
	path, err := configPath()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return "", err
	}
	return path, writeFile(path, append(b, '\n'), 0o644)
}

// writeFile replaces path in one step, so a reader never sees half a file.
func writeFile(path string, data []byte, mode fs.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tokenhog-*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	if err := os.Chmod(tmp.Name(), mode); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// shareCode leaves out Keep: a link is shared, and the command it would
// carry is private to this machine.
func shareCode(cfg catalog.Config) string {
	cfg.Keep = ""
	b, _ := json.Marshal(cfg) // a Config always marshals
	return base64.RawURLEncoding.EncodeToString(b)
}

func site() string {
	if s := os.Getenv("TOKENHOG_SITE"); s != "" {
		return strings.TrimSuffix(s, "/")
	}
	return defaultSite
}

func claudeDir() (string, error) {
	if d := os.Getenv("CLAUDE_CONFIG_DIR"); d != "" {
		return d, nil
	}
	home, err := os.UserHomeDir()
	return filepath.Join(home, ".claude"), err
}

func installTarget() (string, error) {
	name := "tokenhog"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if d := os.Getenv("TOKENHOG_INSTALL_DIR"); d != "" {
		return filepath.Join(d, name), nil
	}
	home, err := os.UserHomeDir()
	return filepath.Join(home, ".local", "bin", name), err
}

func install(code string, replace bool) error {
	cfg, err := loadConfig()
	if err != nil {
		cfg = catalog.C.Defaults // a broken config file is replaced by the install
	}
	keep := cfg.Keep
	if code != "" {
		b, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(code))
		if err != nil {
			return errors.New("that settings code is not complete, copy it again from the website")
		}
		cfg = catalog.C.Defaults
		if err := decodeConfig(b, &cfg); err != nil {
			return fmt.Errorf("settings code: %w", err)
		}
		cfg.Keep = keep // a code from a link never chooses a command to run
	}

	target, err := installTarget()
	if err != nil {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	if self, err = filepath.EvalSymlinks(self); err != nil {
		return err
	}
	if self != target {
		b, err := os.ReadFile(self)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := writeFile(target, b, 0o755); err != nil {
			return err
		}
	}
	dir, err := claudeDir()
	if err != nil {
		return err
	}
	settings := filepath.Join(dir, "settings.json")
	doc, err := os.ReadFile(settings)
	existed := err == nil
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	quoted, _ := json.Marshal(target) // a string always marshals
	cmd := []byte(`{"type": "command", "command": ` + string(quoted) + `, "padding": 0}`)
	out, prev, err := engine.SetKey(doc, "statusLine", cmd)
	if err != nil {
		return fmt.Errorf("%s: %w. Nothing was changed", settings, err)
	}
	ours := prev != nil && strings.Contains(string(prev), "tokenhog")
	if prev != nil && !ours {
		var old struct {
			Command string `json:"command"`
		}
		if json.Unmarshal(prev, &old) == nil {
			cfg.Keep = old.Command
		}
	}
	if replace {
		cfg.Keep = ""
	}
	cfgPath, err := saveConfig(cfg)
	if err != nil {
		return err
	}
	cdir, err := configDir()
	if err != nil {
		return err
	}
	if prev != nil && !strings.Contains(string(prev), "tokenhog") {
		if err := writeFile(filepath.Join(cdir, "previous-statusline.json"), prev, 0o644); err != nil {
			return err
		}
	}
	if existed {
		backup := settings + ".before-tokenhog"
		if _, err := os.Stat(backup); errors.Is(err, fs.ErrNotExist) {
			if err := os.WriteFile(backup, doc, 0o600); err != nil {
				return err
			}
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	mode := fs.FileMode(0o644)
	if info, err := os.Stat(settings); err == nil {
		mode = info.Mode().Perm()
	}
	if err := writeFile(settings, out, mode); err != nil {
		return err
	}

	fmt.Printf("\n  %s\n\n", sample(cfg))
	fmt.Printf("  Installed   %s\n", target)
	fmt.Printf("  Settings    %s\n", cfgPath)
	fmt.Printf("  Claude Code %s now runs it", settings)
	if cfg.Keep != "" {
		fmt.Print("\n  Your status line stays as the first row, tokenhog shows below it.\n  To show only tokenhog: tokenhog install --replace")
	}
	fmt.Println("\n\n  It shows from your next message. Change it any time: tokenhog config")
	return nil
}

func uninstall() error {
	dir, err := claudeDir()
	if err != nil {
		return err
	}
	settings := filepath.Join(dir, "settings.json")
	doc, err := os.ReadFile(settings)
	if err != nil {
		return err
	}
	cdir, err := configDir()
	if err != nil {
		return err
	}
	prevPath := filepath.Join(cdir, "previous-statusline.json")
	prev, err := os.ReadFile(prevPath)
	var out []byte
	switch {
	case err == nil:
		out, _, err = engine.SetKey(doc, "statusLine", prev)
	case errors.Is(err, fs.ErrNotExist):
		out, err = engine.DeleteKey(doc, "statusLine")
	}
	if err != nil {
		return err
	}
	info, err := os.Stat(settings)
	if err != nil {
		return err
	}
	if err := writeFile(settings, out, info.Mode().Perm()); err != nil {
		return err
	}
	target, _ := installTarget()
	fmt.Printf("Claude Code no longer runs tokenhog (%s).\nTo remove it completely, delete %s and %s\n", settings, target, cdir)
	return nil
}

func set(key, value string) error {
	cfg, err := loadConfig()
	if err != nil {
		cfg = catalog.C.Defaults
	}
	m := map[string]any{}
	b, _ := json.Marshal(cfg) // a Config always marshals
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	if _, ok := m[key]; !ok {
		return fmt.Errorf("no setting %q, settings are theme style bar shimmer color parts bar_cells warn_at alert_at", key)
	}
	switch key {
	case "parts":
		m[key] = strings.Split(strings.ReplaceAll(value, " ", ""), ",")
	case "shimmer":
		m[key] = value == "true" || value == "on" || value == "yes"
	case "bar_cells", "warn_at", "alert_at":
		n, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("%s needs a number", key)
		}
		m[key] = n
	default:
		m[key] = value
	}
	b, _ = json.Marshal(m)
	next := catalog.C.Defaults
	if err := decodeConfig(b, &next); err != nil {
		return err
	}
	if _, err := saveConfig(next); err != nil {
		return err
	}
	fmt.Printf("\n  %s\n\n", sample(next))
	return nil
}

func showConfig() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	path, _ := configPath()
	fmt.Printf("\n  %s\n\n", sample(cfg))
	fmt.Printf("  theme %s · style %s · bar %s · shimmer %t · color %s\n", cfg.Theme, cfg.Style, cfg.Bar, cfg.Shimmer, cfg.Color)
	fmt.Printf("  parts %s\n\n", strings.Join(cfg.Parts, ","))
	var themes []string
	for k := range catalog.C.Themes {
		themes = append(themes, k)
	}
	slices.Sort(themes)
	var parts []string
	for _, p := range catalog.C.Parts {
		parts = append(parts, p.ID)
	}
	fmt.Printf("  Themes: %s\n  Parts:  %s\n\n", strings.Join(themes, " "), strings.Join(parts, " "))
	fmt.Printf("  Change one thing:  tokenhog set theme neon\n")
	fmt.Printf("  Edit by hand:      %s\n", path)
	fmt.Printf("  Edit on the web:   %s/#c=%s\n\n", site(), shareCode(cfg))
	return nil
}

func demoView(i int) (engine.View, error) {
	var frame struct {
		View engine.View `json:"view"`
	}
	if i < 0 || i >= len(catalog.C.Demo) {
		return engine.View{}, fmt.Errorf("no demo frame %d", i)
	}
	err := json.Unmarshal(catalog.C.Demo[i], &frame)
	return frame.View, err
}

func sample(cfg catalog.Config) string {
	v, err := demoView(3)
	if err != nil {
		return err.Error()
	}
	return engine.Render(v, engine.NewPainter(cfg, engine.TrueColorTerminal(cfg.Color), 0), 0)
}

func preview() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	var names []string
	for k := range catalog.C.Themes {
		names = append(names, k)
	}
	slices.Sort(names)
	for _, name := range names {
		c := cfg
		c.Theme = name
		fmt.Printf("\n %s\n  %s\n", name, sample(c))
	}
	fmt.Println("\n Pick one: tokenhog set theme NAME")
	return nil
}

func top(path string) error {
	if path == "" {
		dir, err := claudeDir()
		if err != nil {
			return err
		}
		if path, err = latestTranscript(filepath.Join(dir, "projects")); err != nil {
			return err
		}
	}
	st, saveErr, err := engine.LoadSession(path)
	if err != nil {
		return err
	}
	hogs := st.Hogs()
	if len(hogs) == 0 {
		return errors.New("no model calls in that session yet")
	}
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	p := engine.NewPainter(cfg, engine.TrueColorTerminal(cfg.Color), 0)
	fmt.Printf("\n  %s  %s\n\n", p.Glow("What cost the most in this session", p.Theme.Title), p.Paint("dim", filepath.Base(path)))
	for _, h := range hogs[:min(12, len(hogs))] {
		fmt.Printf("  %s %s  %s\n", p.Bar(h.Pct, 20), p.Paint("warn", fmt.Sprintf("%5.1f%%", h.Pct)), p.Paint("text", h.Label))
	}
	fmt.Println(p.Paint("dim", "\n  Shares of cost at API prices. A tool is charged for what its result added to the next call."))
	fmt.Println(p.Paint("dim", "  'rereading context' is the conversation sent again each turn: /clear or /compact cuts it."))
	if saveErr != nil {
		fmt.Println(p.Paint("warn", "  Could not save the cache, the next run reads the whole session again: "+saveErr.Error()))
	}
	fmt.Println()
	return nil
}

func latestTranscript(root string) (string, error) {
	var best string
	var bestTime time.Time
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".jsonl") {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if info.ModTime().After(bestTime) {
			best, bestTime = path, info.ModTime()
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if best == "" {
		return "", fmt.Errorf("no Claude Code sessions under %s", root)
	}
	return best, nil
}

// demoANSI prints every demo frame for one theme and style, truecolor, no
// shimmer phase. scripts/parity.sh compares it with the website's renderer.
func demoANSI(args []string) error {
	cfg := catalog.C.Defaults
	if len(args) > 0 {
		if err := json.Unmarshal([]byte(args[0]), &cfg); err != nil {
			return err
		}
	}
	if err := catalog.C.Validate(cfg); err != nil {
		return err
	}
	p := engine.NewPainter(cfg, true, 0)
	for i := range catalog.C.Demo {
		v, err := demoView(i)
		if err != nil {
			return err
		}
		fmt.Println(engine.Render(v, p, 0))
	}
	return nil
}
