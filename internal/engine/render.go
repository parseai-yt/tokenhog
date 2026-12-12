package engine

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/parseai-yt/tokenhog/catalog"
)

const spark = "▁▂▃▄▅▆▇█"

// Painter turns colour roles into escape codes for one theme.
type Painter struct {
	Theme     catalog.Theme
	Cfg       catalog.Config
	TrueColor bool
	Phase     float64 // 0 to 1, where the shimmer is
	full      string
	empty     string
}

func NewPainter(cfg catalog.Config, trueColor bool, phase float64) Painter {
	bars := catalog.C.Bars[cfg.Bar]
	return Painter{Theme: catalog.C.Themes[cfg.Theme], Cfg: cfg, TrueColor: trueColor, Phase: phase, full: bars[0], empty: bars[1]}
}

// TrueColorTerminal guesses whether the terminal shows 24-bit colour.
func TrueColorTerminal(setting string) bool {
	switch setting {
	case "truecolor":
		return true
	case "256":
		return false
	}
	ct := strings.ToLower(os.Getenv("COLORTERM"))
	if ct == "truecolor" || ct == "24bit" {
		return true
	}
	switch os.Getenv("TERM_PROGRAM") {
	case "iTerm.app", "WezTerm", "ghostty", "vscode", "Hyper", "Tabby", "WarpTerminal":
		return true
	}
	return false
}

func rgb(hex string) (int, int, int) {
	h := strings.TrimPrefix(hex, "#")
	if len(h) != 6 {
		return 255, 255, 255
	}
	n, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return 255, 255, 255
	}
	return int(n >> 16 & 255), int(n >> 8 & 255), int(n & 255)
}

// xterm256 is the nearest colour in the 256-colour palette.
func xterm256(r, g, b int) int {
	levels := []int{0, 95, 135, 175, 215, 255}
	near := func(v int) int {
		best := 0
		for i, l := range levels {
			if abs(l-v) < abs(levels[best]-v) {
				best = i
			}
		}
		return best
	}
	ri, gi, bi := near(r), near(g), near(b)
	cube := 16 + 36*ri + 6*gi + bi
	cd := sq(levels[ri]-r) + sq(levels[gi]-g) + sq(levels[bi]-b)
	avg := (r + g + b) / 3
	gi2 := min(23, max(0, (avg-3)/10))
	gv := 8 + 10*gi2
	if sq(gv-r)+sq(gv-g)+sq(gv-b) < cd {
		return 232 + gi2
	}
	return cube
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func sq(n int) int { return n * n }

func (p Painter) hex(role string) string {
	if strings.HasPrefix(role, "#") {
		return role
	}
	return p.Theme.Color(role)
}

func (p Painter) code(role string, layer int) string {
	r, g, b := rgb(p.hex(role))
	if p.TrueColor {
		return fmt.Sprintf("\x1b[%d;2;%d;%d;%dm", layer, r, g, b)
	}
	return fmt.Sprintf("\x1b[%d;5;%dm", layer, xterm256(r, g, b))
}

// Paint colours text and resets only the foreground, so a pill's background stays.
func (p Painter) Paint(role, text string) string {
	return p.code(role, 38) + text + "\x1b[39m"
}

func blend(stops []string, t float64) string {
	t = math.Max(0, math.Min(1, t))
	if len(stops) == 1 {
		return stops[0]
	}
	pos := t * float64(len(stops)-1)
	i := min(int(pos), len(stops)-2)
	f := pos - float64(i)
	r1, g1, b1 := rgb(stops[i])
	r2, g2, b2 := rgb(stops[i+1])
	mix := func(a, b int) int { return int(math.Round(float64(a) + float64(b-a)*f)) }
	return fmt.Sprintf("#%02x%02x%02x", mix(r1, r2), mix(g1, g2), mix(b1, b2))
}

func (p Painter) stop(stops []string, t float64) string {
	if p.Cfg.Shimmer && len(stops) > 1 {
		return blend(append(append([]string(nil), stops...), stops[0]), math.Mod(t+p.Phase, 1))
	}
	return blend(stops, t)
}

// Glow draws text in a gradient, one colour per character.
func (p Painter) Glow(text string, stops []string) string {
	r := []rune(text)
	n := max(1, len(r)-1)
	var b strings.Builder
	for i, ch := range r {
		b.WriteString(p.Paint(p.stop(stops, float64(i)/float64(n)), string(ch)))
	}
	return b.String()
}

// Bar is a gradient bar of cells, filled to pct.
func (p Painter) Bar(pct float64, cells int) string {
	pct = math.Max(0, math.Min(100, pct))
	filled := int(math.Round(pct / 100 * float64(cells)))
	var b strings.Builder
	for i := 0; i < filled; i++ {
		b.WriteString(p.Paint(p.stop(p.Theme.Gradient, float64(i)/float64(max(1, cells-1))), p.full))
	}
	if filled < cells {
		b.WriteString(p.Paint("empty", strings.Repeat(p.empty, cells-filled)))
	}
	return b.String()
}

func (p Painter) level(n int) string {
	switch {
	case n >= p.Cfg.AlertAt:
		return "alert"
	case n >= p.Cfg.WarnAt:
		return "warn"
	}
	return "ok"
}

func (p Painter) meter(label string, n int, extra string) string {
	return p.Paint("label", label) + " " + p.Bar(float64(n), p.Cfg.BarCells) + " " + p.Paint(p.level(n), fmt.Sprintf("%d%%", n)) + extra
}

// TurnRoles colours each message's bar: the biggest red, above average
// yellow, the rest calm. With fewer than three messages there is no average
// worth comparing to, so all are calm.
func TurnRoles(turns []int64) []string {
	roles := make([]string, len(turns))
	var sum, top int64
	for _, n := range turns {
		sum += n
		top = max(top, n)
	}
	for i, n := range turns {
		switch {
		case len(turns) < 3:
			roles[i] = "hit"
		case n == top:
			roles[i] = "alert"
		case float64(n) > float64(sum)/float64(len(turns)):
			roles[i] = "warn"
		default:
			roles[i] = "hit"
		}
	}
	return roles
}

// Part draws one part, or "" when there is nothing to show for it.
func (p Painter) Part(id string, v View) string {
	switch id {
	case "model":
		if v.Model == "" {
			return ""
		}
		return p.Paint(v.Family, "◆ ") + p.Glow(v.Model, p.Theme.Title)
	case "branch":
		if v.Branch == "" {
			return ""
		}
		return p.Paint("dim", "⎇ ") + p.Paint("text", v.Branch)
	case "context":
		if v.Ctx == nil {
			return ""
		}
		return p.meter("context", *v.Ctx, "")
	case "limit":
		if v.Limit == nil {
			return ""
		}
		extra := ""
		if *v.Limit >= p.Cfg.WarnAt && v.Reset > 0 {
			extra = p.Paint("dim", " resets "+Ago(v.Reset))
		}
		return p.meter("5h", *v.Limit, extra)
	case "week":
		if v.Week == nil {
			return ""
		}
		return p.meter("7d", *v.Week, "")
	case "cost":
		if v.Cost == nil {
			return ""
		}
		return p.Paint("label", "cost") + " " + p.Paint("text", fmt.Sprintf("$%.2f", *v.Cost))
	case "cache":
		c := v.Cache
		if c == nil {
			return ""
		}
		if !c.Warm {
			return p.Paint("label", "cache") + " " + p.Paint("alert", "❄ cold")
		}
		lvl := "ok"
		if share := float64(c.Left) / float64(c.TTL); share < 0.1 {
			lvl = "alert"
		} else if share < 0.3 {
			lvl = "warn"
		}
		return p.Paint("label", "cache") + " " + p.Paint(lvl, "⏱ "+Ago(c.Left))
	case "task":
		t := v.Task
		if t == nil || t.Total == 0 {
			return ""
		}
		mark, text := p.Paint("dim", "○"), Clip(t.Text, 28)
		switch {
		case t.Active:
			mark = p.Paint("warn", "◐")
		case t.Done == t.Total:
			mark, text = p.Paint("ok", "✔"), "all done"
		}
		return mark + " " + p.Paint("text", text) + " " + p.Bar(float64(t.Done)/float64(t.Total)*100, min(t.Total, 8)) + " " + p.Paint("dim", fmt.Sprintf("%d/%d", t.Done, t.Total))
	case "tokens":
		if len(v.Turns) == 0 {
			return ""
		}
		roles := TurnRoles(v.Turns)
		top := slices.Max(v.Turns)
		bars := []rune(spark)
		var b strings.Builder
		for i, n := range v.Turns {
			h := 0
			if top > 0 {
				h = min(7, int(float64(n)/float64(top)*7))
			}
			b.WriteString(p.Paint(roles[i], string(bars[h])))
		}
		last := len(v.Turns) - 1
		return p.Paint("label", "per msg") + " " + b.String() + " " + p.Paint(roles[last], Short(v.Turns[last]))
	case "hog":
		if v.Hog == nil {
			return ""
		}
		return p.Paint("miss", "🔥 ") + p.Glow(Clip(v.Hog.Label, 30), []string{p.Theme.Miss, p.Theme.Alert}) + " " + p.Paint("warn", fmt.Sprintf("%d%%", v.Hog.Pct))
	case "health":
		if len(v.Problems) == 0 {
			return ""
		}
		s := p.Paint(v.Problems[0].Level, v.Problems[0].Text)
		if len(v.Problems) > 1 {
			s += p.Paint("dim", fmt.Sprintf(" +%d", len(v.Problems)-1))
		}
		return s
	}
	return ""
}

// Join puts drawn parts together in the configured style.
func (p Painter) Join(parts []string) string {
	switch p.Cfg.Style {
	case "pills", "rounded":
		bg := p.code("pill", 48)
		left, right := "", ""
		if p.Cfg.Style == "rounded" {
			left, right = p.Paint("pill", "\ue0b6"), p.Paint("pill", "\ue0b4")
		}
		out := make([]string, len(parts))
		for i, s := range parts {
			out[i] = left + bg + " " + s + bg + " \x1b[0m" + right
		}
		return strings.Join(out, " ")
	}
	return strings.Join(parts, p.Paint("sep", "  │  "))
}

// dropOrder is which parts go first when the line is too wide.
var dropOrder = []string{"branch", "tokens", "week", "cost", "model", "cache", "hog", "task", "limit", "context", "health"}

// Render draws the whole line, dropping the least useful parts until it fits
// width columns. width 0 means no limit.
func Render(v View, p Painter, width int) string {
	ids := append([]string(nil), p.Cfg.Parts...)
	for {
		var drawn []string
		for _, id := range ids {
			if s := p.Part(id, v); s != "" {
				drawn = append(drawn, s)
			}
		}
		line := p.Join(drawn)
		if width <= 0 || Width(line) <= width || len(ids) <= 1 {
			return line
		}
		before := len(ids)
		for _, d := range dropOrder {
			if i := indexOf(ids, d); i >= 0 {
				ids = append(ids[:i], ids[i+1:]...)
				break
			}
		}
		if len(ids) == before {
			return line
		}
	}
}

func indexOf(list []string, s string) int {
	for i, x := range list {
		if x == s {
			return i
		}
	}
	return -1
}

// Width counts the columns text takes, skipping escape codes and counting
// emoji as two.
func Width(s string) int {
	n := 0
	for i := 0; i < len(s); {
		if s[i] == 0x1b {
			for i < len(s) && s[i] != 'm' {
				i++
			}
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		i += size
		n += runeWidth(r)
	}
	return n
}

// runeWidth is the columns a terminal gives r: 2 for emoji and East Asian
// wide characters, such as ⏳ or a task written in Chinese, 0 for joiners
// and variation selectors.
func runeWidth(r rune) int {
	switch {
	case r == 0x200B || r == 0x200C || r == 0x200D || (r >= 0xFE00 && r <= 0xFE0F):
		return 0
	case r >= 0x1F000,
		r >= 0x1100 && r <= 0x115F,
		r >= 0x2E80 && r <= 0xA4CF && r != 0x303F,
		r >= 0xAC00 && r <= 0xD7A3,
		r >= 0xF900 && r <= 0xFAFF,
		r >= 0xFE30 && r <= 0xFE4F,
		r >= 0xFF00 && r <= 0xFF60,
		r >= 0xFFE0 && r <= 0xFFE6:
		return 2
	}
	for _, w := range wideSymbols {
		if r >= w[0] && r <= w[1] {
			return 2
		}
	}
	return 1
}

// wideSymbols are the symbols below U+1F000 that terminals draw as emoji.
var wideSymbols = [][2]rune{
	{0x231A, 0x231B}, {0x23E9, 0x23EC}, {0x23F0, 0x23F0}, {0x23F3, 0x23F3}, {0x25FD, 0x25FE},
	{0x2614, 0x2615}, {0x2648, 0x2653}, {0x267F, 0x267F}, {0x2693, 0x2693}, {0x26A1, 0x26A1},
	{0x26AA, 0x26AB}, {0x26BD, 0x26BE}, {0x26C4, 0x26C5}, {0x26CE, 0x26CE}, {0x26D4, 0x26D4},
	{0x26EA, 0x26EA}, {0x26F2, 0x26F3}, {0x26F5, 0x26F5}, {0x26FA, 0x26FA}, {0x26FD, 0x26FD},
	{0x2705, 0x2705}, {0x270A, 0x270B}, {0x2728, 0x2728}, {0x274C, 0x274C}, {0x274E, 0x274E},
	{0x2753, 0x2755}, {0x2757, 0x2757}, {0x2795, 0x2797}, {0x27B0, 0x27B0}, {0x27BF, 0x27BF},
	{0x2B1B, 0x2B1C}, {0x2B50, 0x2B50}, {0x2B55, 0x2B55},
}
