package engine

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/parseai-yt/tokenhog/catalog"
)

// View is everything a status line shows, already worked out. Render turns it
// into text. The website builds the same View for its demo, so both draw alike.
type View struct {
	Model    string    `json:"model,omitempty"`
	Family   string    `json:"family,omitempty"`
	Branch   string    `json:"branch,omitempty"`
	Ctx      *int      `json:"ctx,omitempty"`
	Limit    *int      `json:"limit,omitempty"`
	Reset    int64     `json:"reset,omitempty"`
	Week     *int      `json:"week,omitempty"`
	Cost     *float64  `json:"cost,omitempty"`
	Cache    *CacheV   `json:"cache,omitempty"`
	Task     *TaskV    `json:"task,omitempty"`
	Turns    []int64   `json:"turns,omitempty"`
	Hog      *HogV     `json:"hog,omitempty"`
	Problems []Problem `json:"problems,omitempty"`
}

type CacheV struct {
	Warm bool  `json:"warm"`
	Left int64 `json:"left"`
	TTL  int64 `json:"ttl"`
}

type TaskV struct {
	Text   string `json:"text"`
	Done   int    `json:"done"`
	Total  int    `json:"total"`
	Active bool   `json:"active"`
}

type HogV struct {
	Label string `json:"label"`
	Pct   int    `json:"pct"`
}

type Problem struct {
	Level string `json:"level"`
	Text  string `json:"text"`
}

func pct(f *float64) *int {
	if f == nil {
		return nil
	}
	n := int(math.Round(*f))
	return &n
}

// Build works out the View from Claude Code's input and the session state.
// st may be nil when there is no transcript yet.
func Build(in Input, st *State, now time.Time, cfg catalog.Config, branch string) View {
	v := View{Model: in.Model.DisplayName, Branch: branch, Ctx: pct(in.ContextWindow.UsedPercentage), Cost: in.Cost.TotalCostUSD}
	if v.Model == "" {
		v.Model = in.Model.ID
	}
	lower := strings.ToLower(v.Model + " " + in.Model.ID)
	v.Family = "text"
	for _, f := range []string{"opus", "sonnet", "haiku"} {
		if strings.Contains(lower, f) {
			v.Family = f
			break
		}
	}
	if l := in.RateLimits.FiveHour; l != nil {
		v.Limit = pct(l.UsedPercentage)
		if t, ok := l.resetsAt(); ok && t.After(now) {
			v.Reset = int64(t.Sub(now).Seconds())
		}
	}
	if l := in.RateLimits.SevenDay; l != nil {
		v.Week = pct(l.UsedPercentage)
	}

	var calls []Call
	if st != nil {
		calls = st.Calls()
	}
	var recache int64
	if pc := in.PromptCache; pc != nil && pc.CachingObserved {
		ttl := int64(300)
		if pc.TTL == "1h" {
			ttl = 3600
		}
		left := pc.ExpiresAt - now.Unix()
		v.Cache = &CacheV{Warm: pc.Warm && left > 0, Left: max(left, 0), TTL: ttl}
		recache = pc.RecacheIfCold
	} else if n := len(calls); n > 0 && calls[n-1].TS > 0 {
		last := calls[n-1]
		ttl := int64(300)
		for _, c := range calls[max(0, n-5):] {
			if c.TTL1h {
				ttl = 3600
			}
		}
		left := last.TS + ttl - now.Unix()
		v.Cache = &CacheV{Warm: left > 0, Left: max(left, 0), TTL: ttl}
		recache = last.In + last.Read + last.Write
	}

	if st != nil {
		if len(st.Todos) > 0 {
			v.Task = taskView(st.Todos)
		}
		v.Turns = st.TurnTotals()
		for _, h := range st.Hogs() {
			if !Structural[h.Label] {
				v.Hog = &HogV{Label: h.Label, Pct: int(math.Round(h.Pct))}
				break
			}
		}
	}
	v.Problems = problems(v, st, calls, recache, cfg)
	return v
}

var editTools = map[string]bool{"Edit": true, "Write": true, "MultiEdit": true, "NotebookEdit": true}

// looping finds a tool call repeated with the same input three or more times
// in the recent steps that is getting nowhere: it kept failing, or nothing was
// edited between the repeats. Running the same tests after each edit is
// normal work and does not count.
func looping(st *State) (string, int) {
	byKey := map[string][]int{}
	for i, t := range st.Tools {
		byKey[t.Key] = append(byKey[t.Key], i)
	}
	bestName, best := "", 0
	for _, idx := range byKey {
		if len(idx) < 3 || len(idx) <= best {
			continue
		}
		failed := 0
		for _, i := range idx {
			if st.Results[st.Tools[i].ID] {
				failed++
			}
		}
		edited := false
		for _, t := range st.Tools[idx[0]:idx[len(idx)-1]] {
			if editTools[t.Name] {
				edited = true
				break
			}
		}
		if failed >= 3 || !edited {
			bestName, best = st.Tools[idx[0]].Name, len(idx)
		}
	}
	return bestName, best
}

func taskView(todos []Todo) *TaskV {
	t := &TaskV{Total: len(todos)}
	var next *Todo
	for i := range todos {
		switch todos[i].Status {
		case "completed":
			t.Done++
		case "in_progress":
			if next == nil || !t.Active {
				next, t.Active = &todos[i], true
			}
		default:
			if next == nil {
				next = &todos[i]
			}
		}
	}
	if next != nil {
		t.Text = next.ActiveForm
		if t.Text == "" || !t.Active {
			t.Text = next.Content
		}
	}
	return t
}

// problems lists what is wasting tokens right now, most urgent first.
func problems(v View, st *State, calls []Call, recache int64, cfg catalog.Config) []Problem {
	var out []Problem
	add := func(level, format string, a ...any) { out = append(out, Problem{level, fmt.Sprintf(format, a...)}) }
	if st != nil && len(st.Tools) > 0 {
		if name, n := looping(st); n > 0 {
			add("alert", "🔁 %s looping ×%d", name, n)
		}
		streak := 0
		for i := len(st.Tools) - 1; i >= 0; i-- {
			isErr, ok := st.Results[st.Tools[i].ID]
			if !ok {
				continue
			}
			if !isErr {
				break
			}
			streak++
		}
		if streak >= 3 {
			add("alert", "✖ %d errors in a row", streak)
		}
	}
	if c := v.Cache; c != nil && !c.Warm {
		add("alert", "❄ cache cold · next msg rewrites %s", Short(recache))
	}
	if v.Limit != nil && *v.Limit >= cfg.AlertAt {
		add("alert", "⚠ 5h limit nearly used")
	}
	if v.Ctx != nil && *v.Ctx >= cfg.AlertAt {
		add("alert", "⚠ compaction soon")
	}
	if c := v.Cache; c != nil && c.Warm && float64(c.Left) < 0.3*float64(c.TTL) {
		add("warn", "⏳ cache cold in %s", Ago(c.Left))
	}
	if n := len(calls); n > 0 {
		last := calls[n-1]
		if last.Write > 20_000 && last.Write > last.Read {
			add("warn", "↻ cache rebuilt +%s", Short(last.Write))
		}
	}
	return out
}

// Short writes a token count as 950, 62k or 1.2M.
func Short(n int64) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", math.Round(float64(n)/1e5)/10)
	case n >= 1000:
		return fmt.Sprintf("%dk", (n+500)/1000)
	}
	return fmt.Sprintf("%d", n)
}

// Ago writes seconds as 40s, 12m or 2h07.
func Ago(s int64) string {
	switch {
	case s < 60:
		return fmt.Sprintf("%ds", s)
	case s < 3600:
		return fmt.Sprintf("%dm", s/60)
	}
	return fmt.Sprintf("%dh%02d", s/3600, s%3600/60)
}
