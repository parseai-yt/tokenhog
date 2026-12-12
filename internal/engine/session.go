package engine

import (
	"bufio"
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// Relative token prices, the same on every Claude model: input 1, cache
// write 1.25 for the 5 minute cache and 2 for the 1 hour cache, cache read 0.1,
// output 5.
const (
	wInput   = 1.0
	wWrite   = 1.25
	wWrite1h = 2.0
	wRead    = 0.1
	wOutput  = 5.0

	reread   = "rereading context"
	rebuilds = "cache rebuilds"
	replies  = "Claude's replies"
	yourMsgs = "your messages"

	stateVersion = 4
	keepTurns    = 12
	keepTools    = 12
	keepCalls    = 8
	keepSeen     = 64
)

// Structural causes are the cost of having a conversation at all. The hog
// part skips them and names the biggest specific cause.
var Structural = map[string]bool{reread: true, rebuilds: true, replies: true, yourMsgs: true}

type Call struct {
	TS      int64    `json:"ts"`
	In      int64    `json:"in"`
	Read    int64    `json:"read"`
	Write   int64    `json:"write"`
	Write1h int64    `json:"write1h"`
	Out     int64    `json:"out"`
	TTL1h   bool     `json:"ttl1h"`
	Tools   []string `json:"tools"`
}

type Tool struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	What  string `json:"what"`
	Key   string `json:"key"`
	Label string `json:"label"`
	TS    int64  `json:"ts"`
}

type Todo struct {
	Content    string `json:"content"`
	Status     string `json:"status"`
	ActiveForm string `json:"activeForm"`
}

// State is what we keep about one transcript between runs, so each run only
// reads the lines added since the last one.
type State struct {
	V       int                `json:"v"`
	Path    string             `json:"path"`
	Offset  int64              `json:"offset"`
	Units   map[string]float64 `json:"units"`
	Feeding []string           `json:"feeding"`
	Open    *Call              `json:"open"`
	OpenID  string             `json:"open_id"`
	Recent  []Call             `json:"recent"`
	Seen    []string           `json:"seen"`
	Tools   []Tool             `json:"tools"`
	Results map[string]bool    `json:"results"`
	Todos   []Todo             `json:"todos"`
	Turns   []int64            `json:"turns"`
	Cur     int64              `json:"cur"`
	Calls1  bool               `json:"calls1"`
}

func newState(path string) *State {
	return &State{V: stateVersion, Path: path, Units: map[string]float64{}, Results: map[string]bool{}}
}

func stateFile(transcript string) (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	sum := sha1.Sum([]byte(transcript))
	return filepath.Join(dir, "tokenhog", "sessions", hex.EncodeToString(sum[:8])+".json"), nil
}

// LoadSession reads the saved state for transcript, brings it up to date and
// saves it. saveErr is set when the state could not be saved: the result is
// still right, the next run just reads more.
func LoadSession(transcript string) (st *State, saveErr error, err error) {
	file, ferr := stateFile(transcript)
	st = newState(transcript)
	if ferr == nil {
		if b, rerr := os.ReadFile(file); rerr == nil {
			var old State
			if json.Unmarshal(b, &old) == nil && old.V == stateVersion && old.Path == transcript {
				st = &old
			}
		} else if errors.Is(rerr, fs.ErrNotExist) {
			saveErr = PruneOld(filepath.Dir(file), KeepStateFor, time.Now())
		} else {
			saveErr = rerr
		}
	}
	if err = st.Advance(transcript); err != nil {
		return nil, nil, err
	}
	if ferr != nil {
		return st, ferr, nil
	}
	if werr := st.save(file); werr != nil {
		saveErr = werr
	}
	return st, saveErr, nil
}

// KeepStateFor is how long a session's saved state is kept after its last use.
const KeepStateFor = 30 * 24 * time.Hour

// PruneOld deletes saved session states not used for age. It runs when a new
// session starts, so the folder does not grow with every session ever run.
func PruneOld(dir string, age time.Duration, now time.Time) error {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, e := range entries {
		// .state-* files are saves a crash left half done
		if e.IsDir() || !(strings.HasSuffix(e.Name(), ".json") || strings.HasPrefix(e.Name(), ".state-")) {
			continue
		}
		info, err := e.Info()
		if errors.Is(err, fs.ErrNotExist) {
			continue // another refresh removed it first
		}
		if err != nil {
			return err
		}
		if now.Sub(info.ModTime()) > age {
			if err := os.Remove(filepath.Join(dir, e.Name())); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
		}
	}
	return nil
}

func (s *State) save(file string) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(file), ".state-*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), file)
}

// Advance reads the complete lines added to the transcript since Offset.
func (s *State) Advance(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if info.Size() < s.Offset {
		*s = *newState(path) // the file was replaced or cut: start again
	}
	if _, err := f.Seek(s.Offset, io.SeekStart); err != nil {
		return err
	}
	// Read line by line so a long session never sits in memory whole.
	r := bufio.NewReaderSize(f, 64<<10)
	for {
		line, err := r.ReadBytes('\n')
		if err == io.EOF {
			return nil // what is left is a half written line, read it next time
		}
		if err != nil {
			return err
		}
		s.line(line[:len(line)-1])
		s.Offset += int64(len(line))
	}
}

type entry struct {
	Type      string `json:"type"`
	Timestamp string `json:"timestamp"`
	APIError  bool   `json:"isApiErrorMessage"`
	Message   struct {
		ID      string          `json:"id"`
		Model   string          `json:"model"`
		Usage   *usage          `json:"usage"`
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

type usage struct {
	Input         int64 `json:"input_tokens"`
	CacheRead     int64 `json:"cache_read_input_tokens"`
	CacheWrite    int64 `json:"cache_creation_input_tokens"`
	Output        int64 `json:"output_tokens"`
	CacheCreation struct {
		OneHour int64 `json:"ephemeral_1h_input_tokens"`
	} `json:"cache_creation"`
}

type block struct {
	Type      string          `json:"type"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Input     json.RawMessage `json:"input"`
	ToolUseID string          `json:"tool_use_id"`
	IsError   bool            `json:"is_error"`
}

func (s *State) line(raw []byte) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return
	}
	var e entry
	if json.Unmarshal(raw, &e) != nil {
		return // not every line is a message we understand, such as a corrupt or foreign line
	}
	var ts int64
	if t, err := time.Parse(time.RFC3339Nano, e.Timestamp); err == nil {
		ts = t.Unix()
	}
	switch e.Type {
	case "assistant":
		if e.APIError || e.Message.Model == "<synthetic>" {
			return // Claude Code writes failed requests as messages with no real usage
		}
		id := e.Message.ID
		if u := e.Message.Usage; u != nil && id != s.OpenID && !contains(s.Seen, id) {
			s.finalize()
			s.Open = &Call{TS: ts, In: u.Input, Read: u.CacheRead, Write: u.CacheWrite, Write1h: min(u.CacheCreation.OneHour, u.CacheWrite), Out: u.Output, TTL1h: u.CacheCreation.OneHour > 0}
			s.OpenID = id
			s.Seen = tail(append(s.Seen, id), keepSeen)
		}
		var blocks []block
		if json.Unmarshal(e.Message.Content, &blocks) != nil {
			return
		}
		for _, b := range blocks {
			if b.Type != "tool_use" {
				continue
			}
			t := newTool(b, ts)
			s.Tools = tail(append(s.Tools, t), keepTools)
			if s.Open != nil && s.OpenID == id {
				s.Open.Tools = append(s.Open.Tools, t.Label)
			}
			if b.Name == "TodoWrite" {
				var in struct {
					Todos []Todo `json:"todos"`
				}
				if json.Unmarshal(b.Input, &in) == nil {
					s.Todos = in.Todos
				}
			}
		}
		s.pruneResults()
	case "user":
		c := bytes.TrimSpace(e.Message.Content)
		if len(c) > 0 && c[0] == '"' {
			var text string
			if json.Unmarshal(c, &text) == nil && strings.TrimSpace(text) != "" {
				s.finalize()
				s.newTurn()
				s.Feeding = []string{yourMsgs}
			}
			return
		}
		var blocks []block
		if json.Unmarshal(c, &blocks) != nil {
			return
		}
		typed := false
		for _, b := range blocks {
			switch b.Type {
			case "tool_result":
				s.Results[b.ToolUseID] = b.IsError
			case "text":
				typed = true
			}
		}
		s.finalize()
		if typed {
			s.newTurn()
			s.Feeding = []string{yourMsgs}
		}
	}
}

// finalize charges the open call's tokens to their causes. Fresh input goes to
// whatever fed it: the tool results or your message since the last call.
// Output goes to the tools the call started, or to Claude's reply.
func (s *State) finalize() {
	if s.Open == nil {
		return
	}
	c := *s.Open
	charge(s.Units, c, s.Feeding, s.Calls1)
	s.Calls1 = true
	if len(c.Tools) > 0 {
		s.Feeding = append([]string(nil), c.Tools...)
	}
	s.Recent = tail(append(s.Recent, c), keepCalls)
	s.Cur += c.In + c.Read + c.Write
	s.Open = nil
}

// Rebuilt reports whether a call wrote the cache again from scratch. The first
// call of a session always writes it, so it only counts after an earlier call.
func Rebuilt(c Call, earlier bool) bool {
	return earlier && c.Write > 20_000 && c.Write > c.Read
}

func charge(units map[string]float64, c Call, feeding []string, earlier bool) {
	units[reread] += float64(c.Read) * wRead
	fresh := float64(c.In)*wInput + float64(c.Write-c.Write1h)*wWrite + float64(c.Write1h)*wWrite1h
	if Rebuilt(c, earlier) {
		units[rebuilds] += fresh
	} else {
		if len(feeding) == 0 {
			feeding = []string{yourMsgs}
		}
		for _, f := range feeding {
			units[f] += fresh / float64(len(feeding))
		}
	}
	writers := c.Tools
	if len(writers) == 0 {
		writers = []string{replies}
	}
	for _, w := range writers {
		units[w] += float64(c.Out) * wOutput / float64(len(writers))
	}
}

func (s *State) newTurn() {
	if s.Cur > 0 {
		s.Turns = tail(append(s.Turns, s.Cur), keepTurns)
	}
	s.Cur = 0
}

// TurnTotals is the tokens sent to the model for each of your recent
// messages, counting every call Claude made to answer it. The last one is the
// message in progress.
func (s *State) TurnTotals() []int64 {
	cur := s.Cur
	if s.Open != nil {
		cur += s.Open.In + s.Open.Read + s.Open.Write
	}
	out := append([]int64(nil), s.Turns...)
	if cur > 0 {
		out = append(out, cur)
	}
	return tail(out, keepTurns)
}

// Calls is the recent calls including the one in progress.
func (s *State) Calls() []Call {
	calls := append([]Call(nil), s.Recent...)
	if s.Open != nil {
		calls = append(calls, *s.Open)
	}
	return tail(calls, keepCalls)
}

type Hog struct {
	Label string
	Pct   float64
}

// Hogs ranks causes by their share of the session's cost so far.
func (s *State) Hogs() []Hog {
	units := make(map[string]float64, len(s.Units)+4)
	for k, v := range s.Units {
		units[k] = v
	}
	if s.Open != nil {
		charge(units, *s.Open, s.Feeding, s.Calls1)
	}
	var total float64
	for _, v := range units {
		total += v
	}
	if total <= 0 {
		return nil
	}
	hogs := make([]Hog, 0, len(units))
	for k, v := range units {
		if v > 0 {
			hogs = append(hogs, Hog{k, v / total * 100})
		}
	}
	sort.Slice(hogs, func(i, j int) bool {
		if hogs[i].Pct != hogs[j].Pct {
			return hogs[i].Pct > hogs[j].Pct
		}
		return hogs[i].Label < hogs[j].Label
	})
	return hogs
}

func (s *State) pruneResults() {
	if len(s.Results) <= 4*keepTools {
		return
	}
	keep := map[string]bool{}
	for _, t := range s.Tools {
		keep[t.ID] = true
	}
	for id := range s.Results {
		if !keep[id] {
			delete(s.Results, id)
		}
	}
}

func newTool(b block, ts int64) Tool {
	name := b.Name
	if i := strings.LastIndex(name, "__"); i >= 0 {
		name = name[i+2:]
	}
	var in map[string]any
	_ = json.Unmarshal(b.Input, &in) // a tool with no readable input still counts, it just has no description
	what := describe(b.Name, in)
	label := name
	if what != "" {
		label = name + " " + Clip(what, 26)
	}
	h := fnv.New64a()
	h.Write([]byte(b.Name))
	h.Write([]byte{0})
	h.Write(compact(b.Input))
	return Tool{ID: b.ID, Name: name, What: what, Key: fmt.Sprintf("%x", h.Sum64()), Label: label, TS: ts}
}

func describe(name string, in map[string]any) string {
	str := func(k string) string {
		v, _ := in[k].(string)
		return v
	}
	if name == "Bash" {
		if d := str("description"); d != "" {
			return d
		}
		return str("command")
	}
	for _, k := range []string{"file_path", "notebook_path", "path", "pattern", "url", "query", "description", "prompt"} {
		if v := str(k); v != "" {
			if strings.HasSuffix(k, "path") {
				return filepath.Base(v)
			}
			return v
		}
	}
	return ""
}

func compact(raw json.RawMessage) []byte {
	var b bytes.Buffer
	if json.Compact(&b, raw) != nil {
		return raw
	}
	return b.Bytes()
}

// Clip keeps text to n characters on one line, ending with … when cut.
func Clip(text string, n int) string {
	text = strings.Join(strings.Fields(text), " ")
	if utf8.RuneCountInString(text) <= n {
		return text
	}
	r := []rune(text)
	return string(r[:n-1]) + "…"
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func tail[T any](s []T, n int) []T {
	if len(s) > n {
		return append([]T(nil), s[len(s)-n:]...)
	}
	return s
}
