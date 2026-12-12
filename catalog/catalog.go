// Package catalog holds the themes, parts and defaults that the program and
// the website share. catalog.json is the single source, the site gets a copy.
package catalog

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
)

//go:embed catalog.json
var Raw []byte

type Theme struct {
	Opus     string   `json:"opus"`
	Sonnet   string   `json:"sonnet"`
	Haiku    string   `json:"haiku"`
	Label    string   `json:"label"`
	Text     string   `json:"text"`
	Dim      string   `json:"dim"`
	Sep      string   `json:"sep"`
	Empty    string   `json:"empty"`
	OK       string   `json:"ok"`
	Warn     string   `json:"warn"`
	Alert    string   `json:"alert"`
	Hit      string   `json:"hit"`
	Miss     string   `json:"miss"`
	Pill     string   `json:"pill"`
	Gradient []string `json:"gradient"`
	Title    []string `json:"title"`
}

// Color is the hex colour for a role name such as "ok" or "label".
func (t Theme) Color(role string) string {
	switch role {
	case "opus":
		return t.Opus
	case "sonnet":
		return t.Sonnet
	case "haiku":
		return t.Haiku
	case "label":
		return t.Label
	case "dim":
		return t.Dim
	case "sep":
		return t.Sep
	case "empty":
		return t.Empty
	case "ok":
		return t.OK
	case "warn":
		return t.Warn
	case "alert":
		return t.Alert
	case "hit":
		return t.Hit
	case "miss":
		return t.Miss
	case "pill":
		return t.Pill
	}
	return t.Text
}

type Part struct {
	ID    string `json:"id"`
	Group string `json:"group"`
	Name  string `json:"name"`
	About string `json:"about"`
}

type Config struct {
	Theme    string   `json:"theme"`
	Style    string   `json:"style"`
	Bar      string   `json:"bar"`
	Shimmer  bool     `json:"shimmer"`
	Color    string   `json:"color"`
	Parts    []string `json:"parts"`
	BarCells int      `json:"bar_cells"`
	WarnAt   int      `json:"warn_at"`
	AlertAt  int      `json:"alert_at"`
	// Keep is the status line command you had before tokenhog. Its output
	// shows as the first row, so installing tokenhog adds to it.
	Keep string `json:"keep,omitempty"`
}

type Catalog struct {
	Name     string               `json:"name"`
	Groups   map[string]string    `json:"groups"`
	Parts    []Part               `json:"parts"`
	Bars     map[string][2]string `json:"bars"`
	Styles   map[string]string    `json:"styles"`
	Defaults Config               `json:"defaults"`
	Themes   map[string]Theme     `json:"themes"`
	Demo     []json.RawMessage    `json:"demo"`
}

var C = load()

func load() Catalog {
	var c Catalog
	if err := json.Unmarshal(Raw, &c); err != nil {
		panic("catalog.json is invalid: " + err.Error())
	}
	return c
}

// Validate says what is wrong with cfg, naming the field.
func (c Catalog) Validate(cfg Config) error {
	if _, ok := c.Themes[cfg.Theme]; !ok {
		return fmt.Errorf("unknown theme %q", cfg.Theme)
	}
	if _, ok := c.Styles[cfg.Style]; !ok {
		return fmt.Errorf("unknown style %q", cfg.Style)
	}
	if _, ok := c.Bars[cfg.Bar]; !ok {
		return fmt.Errorf("unknown bar %q", cfg.Bar)
	}
	if !slices.Contains([]string{"auto", "truecolor", "256"}, cfg.Color) {
		return fmt.Errorf("color must be auto, truecolor or 256, not %q", cfg.Color)
	}
	seen := map[string]bool{}
	for _, p := range cfg.Parts {
		if !slices.ContainsFunc(c.Parts, func(x Part) bool { return x.ID == p }) {
			return fmt.Errorf("unknown part %q", p)
		}
		if seen[p] {
			return fmt.Errorf("part %q is listed twice", p)
		}
		seen[p] = true
	}
	if cfg.BarCells < 3 || cfg.BarCells > 20 {
		return fmt.Errorf("bar_cells must be 3 to 20, not %d", cfg.BarCells)
	}
	if cfg.WarnAt < 1 || cfg.AlertAt > 100 || cfg.WarnAt >= cfg.AlertAt {
		return fmt.Errorf("need 1 <= warn_at < alert_at <= 100, got %d and %d", cfg.WarnAt, cfg.AlertAt)
	}
	return nil
}
