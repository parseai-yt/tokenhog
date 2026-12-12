package engine

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/parseai-yt/tokenhog/catalog"
)

var ansi = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func plain(s string) string { return ansi.ReplaceAllString(s, "") }

type fx struct {
	lines []string
	n     int
	ts    time.Time
}

func (f *fx) at() string { f.ts = f.ts.Add(10 * time.Second); return f.ts.Format(time.RFC3339Nano) }

func (f *fx) you(text string) {
	b, _ := json.Marshal(map[string]any{"type": "user", "timestamp": f.at(), "message": map[string]any{"role": "user", "content": text}})
	f.lines = append(f.lines, string(b))
}

// call writes an assistant message the way Claude Code does: one line per
// content block, each repeating the same usage.
func (f *fx) call(in, read, write, out int, tools ...map[string]any) []string {
	f.n++
	id := fmt.Sprintf("msg_%d", f.n)
	u := map[string]any{"input_tokens": in, "cache_read_input_tokens": read, "cache_creation_input_tokens": write, "output_tokens": out,
		"cache_creation": map[string]any{"ephemeral_1h_input_tokens": write}}
	blocks := []map[string]any{{"type": "text", "text": "ok"}}
	var ids []string
	for i, t := range tools {
		tid := fmt.Sprintf("tu_%d_%d", f.n, i)
		ids = append(ids, tid)
		blocks = append(blocks, map[string]any{"type": "tool_use", "id": tid, "name": t["name"], "input": t["input"]})
	}
	ts := f.at()
	for _, b := range blocks {
		line, _ := json.Marshal(map[string]any{"type": "assistant", "timestamp": ts, "message": map[string]any{"id": id, "usage": u, "content": []any{b}}})
		f.lines = append(f.lines, string(line))
	}
	return ids
}

func (f *fx) result(id string, isErr bool) {
	b, _ := json.Marshal(map[string]any{"type": "user", "timestamp": f.at(), "message": map[string]any{"role": "user",
		"content": []any{map[string]any{"type": "tool_result", "tool_use_id": id, "is_error": isErr, "content": "x"}}}})
	f.lines = append(f.lines, string(b))
}

func tool(name string, input map[string]any) map[string]any {
	return map[string]any{"name": name, "input": input}
}

func session(t *testing.T) (*fx, string) {
	t.Helper()
	f := &fx{ts: time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)}
	f.you("fix the flaky test")
	ids := f.call(3, 0, 30000, 200, tool("TodoWrite", map[string]any{"todos": []any{
		map[string]any{"content": "Reproduce", "status": "completed", "activeForm": "Reproducing"},
		map[string]any{"content": "Fix retry", "status": "in_progress", "activeForm": "Fixing retry"},
		map[string]any{"content": "Add test", "status": "pending", "activeForm": "Adding test"}}}))
	f.result(ids[0], false)
	ids = f.call(3, 30000, 500, 100, tool("Read", map[string]any{"file_path": "/app/payments/retry.py"}))
	f.result(ids[0], false)
	for i := 0; i < 4; i++ {
		ids = f.call(3, 50000+i*1000, 40000, 80, tool("Bash", map[string]any{"command": "npm test payments", "description": "Run payment tests"}))
		f.result(ids[0], true)
	}
	f.call(3, 60000, 900, 50)
	path := filepath.Join(t.TempDir(), "s.jsonl")
	if err := os.WriteFile(path, []byte(strings.Join(f.lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return f, path
}

func cfg() catalog.Config { return catalog.C.Defaults }

func TestSessionFindsTaskLoopErrorsAndHog(t *testing.T) {
	f, path := session(t)
	st := newState(path)
	if err := st.Advance(path); err != nil {
		t.Fatal(err)
	}
	v := Build(Input{}, st, f.ts.Add(time.Minute), cfg(), "")
	if v.Task == nil || v.Task.Text != "Fixing retry" || v.Task.Done != 1 || v.Task.Total != 3 || !v.Task.Active {
		t.Fatalf("task = %+v", v.Task)
	}
	if got := v.Turns; len(got) != 1 || got[0] != 3*7+30000+30500+4*(40000)+50000+51000+52000+53000+60000+900 {
		t.Fatalf("turns = %v, want one message with every call's tokens sent", got)
	}
	var texts []string
	for _, p := range v.Problems {
		texts = append(texts, p.Text)
	}
	got := strings.Join(texts, " | ")
	for _, want := range []string{"🔁 Bash looping ×4", "✖ 4 errors in a row"} {
		if !strings.Contains(got, want) {
			t.Errorf("problems %q missing %q", got, want)
		}
	}
	if v.Hog == nil || v.Hog.Label != "Bash Run payment tests" {
		t.Fatalf("hog = %+v, want the looping Bash call", v.Hog)
	}
	if len(st.Calls()) != 7 {
		t.Fatalf("calls = %d, want 7: usage repeated per block must count once", len(st.Calls()))
	}
}

func loopSession(t *testing.T, edits, fail bool) *State {
	t.Helper()
	f := &fx{ts: time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)}
	f.you("make the tests pass")
	for i := 0; i < 3; i++ {
		if edits {
			id := f.call(3, 1000, 10, 10, tool("Edit", map[string]any{"file_path": "/app/a.py", "old_string": fmt.Sprint(i)}))
			f.result(id[0], false)
		}
		id := f.call(3, 1000, 10, 10, tool("Bash", map[string]any{"command": "npm test"}))
		f.result(id[0], fail)
	}
	path := filepath.Join(t.TempDir(), "s.jsonl")
	os.WriteFile(path, []byte(strings.Join(f.lines, "\n")+"\n"), 0o644)
	st := newState(path)
	if err := st.Advance(path); err != nil {
		t.Fatal(err)
	}
	return st
}

func TestLoopNeedsNoProgress(t *testing.T) {
	for _, c := range []struct {
		edits, fail, loop bool
	}{
		{edits: true, fail: false, loop: false}, // edit, test, edit, test: normal work
		{edits: true, fail: true, loop: true},   // keeps failing whatever it changes
		{edits: false, fail: false, loop: true}, // same command, nothing changed
	} {
		name, n := looping(loopSession(t, c.edits, c.fail))
		if (n > 0) != c.loop {
			t.Errorf("edits %v fail %v: looping = %q ×%d, want loop %v", c.edits, c.fail, name, n, c.loop)
		}
	}
}

func TestTurnsSplitOnYourMessages(t *testing.T) {
	f := &fx{ts: time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)}
	f.you("one")
	f.call(10, 100, 0, 5)
	f.call(10, 200, 0, 5)
	f.you("two")
	f.call(10, 300, 0, 5)
	path := filepath.Join(t.TempDir(), "s.jsonl")
	os.WriteFile(path, []byte(strings.Join(f.lines, "\n")+"\n"), 0o644)
	st := newState(path)
	st.Advance(path)
	if got := fmt.Sprint(st.TurnTotals()); got != "[320 310]" {
		t.Fatalf("turns = %s, want [320 310]", got)
	}
}

func TestTurnRoles(t *testing.T) {
	if got := fmt.Sprint(TurnRoles([]int64{100, 300, 200, 50})); got != "[hit alert warn hit]" {
		t.Fatalf("roles = %s", got)
	}
	if got := fmt.Sprint(TurnRoles([]int64{100, 900})); got != "[hit hit]" {
		t.Fatalf("two messages = %s, want no colouring yet", got)
	}
}

func TestPruneOldKeepsRecent(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	for name, age := range map[string]time.Duration{"old.json": 40 * 24 * time.Hour, "new.json": time.Hour, "keep.txt": 90 * 24 * time.Hour} {
		p := filepath.Join(dir, name)
		os.WriteFile(p, []byte("{}"), 0o644)
		os.Chtimes(p, now.Add(-age), now.Add(-age))
	}
	if err := PruneOld(dir, KeepStateFor, now); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{"old.json": false, "new.json": true, "keep.txt": true} {
		if _, err := os.Stat(filepath.Join(dir, name)); (err == nil) != want {
			t.Errorf("%s exists = %v, want %v", name, err == nil, want)
		}
	}
	if err := PruneOld(filepath.Join(dir, "missing"), KeepStateFor, now); err != nil {
		t.Fatalf("missing folder: %v", err)
	}
}

func TestHealthHiddenWhenFine(t *testing.T) {
	c := cfg()
	c.Parts = []string{"health"}
	if got := Render(demo(t, 3), NewPainter(c, true, 0), 0); got != "" {
		t.Fatalf("health with no problems drew %q, want nothing", plain(got))
	}
}

func TestIncrementalMatchesOneRead(t *testing.T) {
	f, path := session(t)
	whole := newState(path)
	if err := whole.Advance(path); err != nil {
		t.Fatal(err)
	}
	all := strings.Join(f.lines, "\n") + "\n"
	for cut := 1; cut < len(all); cut += 97 {
		p := filepath.Join(t.TempDir(), "s.jsonl")
		os.WriteFile(p, []byte(all[:cut]), 0o644)
		st := newState(p)
		if err := st.Advance(p); err != nil {
			t.Fatal(err)
		}
		os.WriteFile(p, []byte(all), 0o644)
		if err := st.Advance(p); err != nil {
			t.Fatal(err)
		}
		st.Path = path
		a, _ := json.Marshal(st)
		b, _ := json.Marshal(whole)
		if string(a) != string(b) {
			t.Fatalf("reading in two steps (cut at byte %d) differs from one read", cut)
		}
	}
}

func TestShrunkTranscriptStartsAgain(t *testing.T) {
	_, path := session(t)
	st := newState(path)
	st.Advance(path)
	os.WriteFile(path, []byte(`{"type":"user","message":{"content":"hi"}}`+"\n"), 0o644)
	if err := st.Advance(path); err != nil {
		t.Fatal(err)
	}
	if len(st.Calls()) != 0 || st.Offset == 0 {
		t.Fatalf("state after the file shrank: calls %d offset %d", len(st.Calls()), st.Offset)
	}
}

func TestLoadSessionSavesAndResumes(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	_, path := session(t)
	a, saveErr, err := LoadSession(path)
	if err != nil || saveErr != nil {
		t.Fatal(err, saveErr)
	}
	b, saveErr, err := LoadSession(path)
	if err != nil || saveErr != nil {
		t.Fatal(err, saveErr)
	}
	if a.Offset != b.Offset || len(b.Calls()) != len(a.Calls()) {
		t.Fatal("second load did not resume from the saved state")
	}
}

func TestPromptCacheDrivesCacheWarnings(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	cold := &PromptCache{CachingObserved: true, Warm: false, TTL: "1h", ExpiresAt: now.Unix() - 5, RecacheIfCold: 142_000}
	v := Build(Input{PromptCache: cold}, nil, now, cfg(), "")
	if len(v.Problems) == 0 || v.Problems[0].Text != "❄ cache cold · next msg rewrites 142k" {
		t.Fatalf("problems = %+v", v.Problems)
	}
	soon := &PromptCache{CachingObserved: true, Warm: true, TTL: "1h", ExpiresAt: now.Unix() + 600}
	v = Build(Input{PromptCache: soon}, nil, now, cfg(), "")
	if len(v.Problems) != 1 || v.Problems[0].Text != "⏳ cache cold in 10m" {
		t.Fatalf("problems = %+v", v.Problems)
	}
}

func TestResetsAtShapes(t *testing.T) {
	want := time.Unix(1797049800, 0)
	for _, raw := range []string{`1797049800`, `1797049800000`, `"2026-12-12T00:30:00Z"`} {
		l := &Limit{ResetsAt: json.RawMessage(raw)}
		got, ok := l.resetsAt()
		if !ok || (raw != `"2026-12-12T00:30:00Z"` && !got.Equal(want)) {
			t.Errorf("resets_at %s: got %v %v", raw, got, ok)
		}
	}
}

func demo(t *testing.T, i int) View {
	var frame struct {
		View View `json:"view"`
	}
	if err := json.Unmarshal(catalog.C.Demo[i], &frame); err != nil {
		t.Fatal(err)
	}
	return frame.View
}

func TestRenderPlainText(t *testing.T) {
	c := cfg()
	c.Style, c.Shimmer = "plain", false
	got := plain(Render(demo(t, 2), NewPainter(c, true, 0), 0))
	want := "context ▰▰▰▱▱▱▱▱ 38%  │  5h ▰▰▰▱▱▱▱▱ 41%  │  per msg ▃▂▃▂█ 612k  │  ◐ Reproducing the failure ▱▱▱ 0/3  │  🔥 Bash npm test payments 24%  │  🔁 Bash looping ×4 +1"
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestRenderFitsWidth(t *testing.T) {
	c := cfg()
	c.Parts = append([]string{"branch", "activity"}, c.Parts...)
	full := Render(demo(t, 3), NewPainter(c, true, 0), 0)
	fitted := Render(demo(t, 3), NewPainter(c, true, 0), 100)
	if Width(fitted) > 100 || Width(full) <= 100 {
		t.Fatalf("full %d fitted %d", Width(full), Width(fitted))
	}
	if strings.Contains(plain(fitted), "fix/retry") || !strings.Contains(plain(fitted), "context") {
		t.Fatalf("dropped the wrong parts: %s", plain(fitted))
	}
}

func Test256ColourFallback(t *testing.T) {
	c := cfg()
	line := Render(demo(t, 3), NewPainter(c, false, 0), 0)
	if strings.Contains(line, "38;2;") || !strings.Contains(line, "38;5;") {
		t.Fatal("256-colour mode still writes 24-bit codes")
	}
	for hex, want := range map[string]int{"#000000": 16, "#ffffff": 231, "#ff0000": 196, "#808080": 244} {
		r, g, b := rgb(hex)
		if got := xterm256(r, g, b); got != want {
			t.Errorf("xterm256(%s) = %d, want %d", hex, got, want)
		}
	}
}

func TestEveryThemeRendersEveryPart(t *testing.T) {
	for name := range catalog.C.Themes {
		c := cfg()
		c.Theme = name
		for _, p := range catalog.C.Parts {
			c.Parts = []string{p.ID}
			if Render(demo(t, 6), NewPainter(c, true, 0.3), 0) == "" && p.ID != "branch" {
				t.Errorf("theme %s part %s drew nothing", name, p.ID)
			}
		}
	}
}

func TestSetKeyKeepsTheRestOfTheFile(t *testing.T) {
	doc := "{\n  \"model\": \"opus\",\n  \"statusLine\": {\"type\": \"command\", \"command\": \"old.sh\"},\n  \"env\": {\"A\": \"1\"}\n}\n"
	out, prev, err := SetKey([]byte(doc), "statusLine", []byte(`{"type": "command", "command": "tokenhog"}`))
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(doc, `{"type": "command", "command": "old.sh"}`, `{"type": "command", "command": "tokenhog"}`, 1)
	if string(out) != want || !strings.Contains(string(prev), "old.sh") {
		t.Fatalf("got %s prev %s", out, prev)
	}
	out, prev, err = SetKey([]byte("{\n  \"model\": \"opus\"\n}\n"), "statusLine", []byte(`{"x": 1}`))
	if err != nil || prev != nil || string(out) != "{\n  \"model\": \"opus\",\n  \"statusLine\": {\"x\": 1}\n}\n" {
		t.Fatalf("insert: %q %v", out, err)
	}
	for _, empty := range []string{"", "{}", "{ }\n"} {
		out, _, err = SetKey([]byte(empty), "statusLine", []byte(`{"x": 1}`))
		if err != nil || !json.Valid(out) || !strings.Contains(string(out), `"statusLine": {"x": 1}`) {
			t.Fatalf("empty %q: %q %v", empty, out, err)
		}
	}
	if _, _, err := SetKey([]byte("{ broken"), "statusLine", []byte(`{}`)); err == nil {
		t.Fatal("broken settings must be refused, not overwritten")
	}
}

func TestDeleteKey(t *testing.T) {
	for doc, want := range map[string]string{
		`{"a": 1, "statusLine": {"x": 1}, "b": 2}`: `{"a": 1, "b": 2}`,
		`{"statusLine": {"x": 1}, "b": 2}`:         `{ "b": 2}`,
		`{"a": 1, "statusLine": {"x": 1}}`:         `{"a": 1}`,
		`{"statusLine": {"x": 1}}`:                 `{}`,
	} {
		out, err := DeleteKey([]byte(doc), "statusLine")
		if err != nil || string(out) != want {
			t.Errorf("DeleteKey(%s) = %q %v, want %q", doc, out, err, want)
		}
	}
}

func TestBranch(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, ".git"), 0o755)
	os.WriteFile(filepath.Join(root, ".git", "HEAD"), []byte("ref: refs/heads/fix/retry\n"), 0o644)
	sub := filepath.Join(root, "a", "b")
	os.MkdirAll(sub, 0o755)
	if got := Branch(sub); got != "fix/retry" {
		t.Fatalf("Branch = %q", got)
	}
	if got := Branch(t.TempDir()); got != "" {
		t.Fatalf("Branch outside a repo = %q", got)
	}
}

func advance(t *testing.T, lines []string) *State {
	t.Helper()
	path := filepath.Join(t.TempDir(), "s.jsonl")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	st := newState(path)
	if err := st.Advance(path); err != nil {
		t.Fatal(err)
	}
	return st
}

func TestOneHourCacheWritesCostMore(t *testing.T) {
	short := Call{Write: 1000}
	long := Call{Write: 1000, Write1h: 1000}
	a, b := map[string]float64{}, map[string]float64{}
	charge(a, short, []string{"x"}, true)
	charge(b, long, []string{"x"}, true)
	if a["x"] != 1250 || b["x"] != 2000 {
		t.Fatalf("5m write charged %v, 1h write charged %v, want 1250 and 2000", a["x"], b["x"])
	}
}

func TestFirstCallIsNotARebuild(t *testing.T) {
	f := &fx{ts: time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)}
	f.you("hello")
	f.call(3, 21000, 46000, 50)
	st := advance(t, f.lines)
	v := Build(Input{}, st, f.ts.Add(time.Second), cfg(), "")
	for _, p := range v.Problems {
		if strings.Contains(p.Text, "cache rebuilt") {
			t.Fatalf("a session's first call was reported as %q", p.Text)
		}
	}
	for _, h := range st.Hogs() {
		if h.Label == rebuilds {
			t.Fatalf("a session's first call was charged to %q", rebuilds)
		}
	}
	f.result("none", false)
	f.call(3, 10000, 60000, 50)
	st = advance(t, f.lines)
	v = Build(Input{}, st, f.ts.Add(time.Second), cfg(), "")
	found := false
	for _, p := range v.Problems {
		found = found || strings.Contains(p.Text, "cache rebuilt")
	}
	if !found {
		t.Fatal("a later call that rewrote the cache was not reported")
	}
}

func TestAPIErrorEntriesAreNotCalls(t *testing.T) {
	f := &fx{ts: time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)}
	f.you("hello")
	for _, synthetic := range []map[string]any{
		{"type": "assistant", "timestamp": f.at(), "isApiErrorMessage": true, "message": map[string]any{"id": "e1", "model": "<synthetic>", "usage": map[string]any{"input_tokens": 0}, "content": []any{}}},
		{"type": "assistant", "timestamp": f.at(), "message": map[string]any{"id": "e2", "model": "<synthetic>", "usage": map[string]any{"input_tokens": 0}, "content": []any{}}},
	} {
		b, _ := json.Marshal(synthetic)
		f.lines = append(f.lines, string(b))
	}
	f.call(3, 0, 5000, 50)
	st := advance(t, f.lines)
	if n := len(st.Calls()); n != 1 {
		t.Fatalf("calls = %d, want 1: failed requests are not model calls", n)
	}
}

func TestLongLinesAndHalfLines(t *testing.T) {
	f := &fx{ts: time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)}
	f.you(strings.Repeat("x", 300_000))
	f.call(3, 0, 5000, 50)
	path := filepath.Join(t.TempDir(), "s.jsonl")
	all := strings.Join(f.lines, "\n") + "\n"
	half := `{"type":"assistant","message":{"id":"m9"`
	os.WriteFile(path, []byte(all+half), 0o644)
	st := newState(path)
	if err := st.Advance(path); err != nil {
		t.Fatal(err)
	}
	if st.Offset != int64(len(all)) || len(st.Calls()) != 1 {
		t.Fatalf("offset %d calls %d, want %d and 1: a half written line waits for the next read", st.Offset, len(st.Calls()), len(all))
	}
}

func TestGetKeyAndSetKeyUseTheLastCopy(t *testing.T) {
	doc := []byte(`{"statusLine": {"command": "a"}, "x": 1, "statusLine": {"command": "b"}}`)
	got, err := GetKey(doc, "statusLine")
	if err != nil || string(got) != `{"command": "b"}` {
		t.Fatalf("GetKey = %s, %v", got, err)
	}
	out, prev, err := SetKey(doc, "statusLine", []byte(`{"command": "c"}`))
	if err != nil || string(prev) != `{"command": "b"}` {
		t.Fatalf("SetKey previous = %s, %v", prev, err)
	}
	if want := `{"statusLine": {"command": "a"}, "x": 1, "statusLine": {"command": "c"}}`; string(out) != want {
		t.Fatalf("SetKey wrote %s, want %s", out, want)
	}
	if got, err := GetKey([]byte(`{"x": 1}`), "statusLine"); got != nil || err != nil {
		t.Fatalf("missing key = %s, %v", got, err)
	}
}

func TestWidthCountsWideCharacters(t *testing.T) {
	for s, want := range map[string]int{"⏳ 8m": 5, "🔥 x": 4, "✖ 2": 3, "修复测试": 8, "a\x1b[31mb\x1b[0m": 2} {
		if got := Width(s); got != want {
			t.Errorf("Width(%q) = %d, want %d", s, got, want)
		}
	}
}
