package engine

import (
	"encoding/json"
	"strconv"
	"time"
)

// Input is the part of the JSON Claude Code sends a status line command that we read.
type Input struct {
	SessionID      string `json:"session_id"`
	TranscriptPath string `json:"transcript_path"`
	Cwd            string `json:"cwd"`
	Model          struct {
		ID          string `json:"id"`
		DisplayName string `json:"display_name"`
	} `json:"model"`
	Workspace struct {
		CurrentDir string `json:"current_dir"`
	} `json:"workspace"`
	Cost struct {
		TotalCostUSD *float64 `json:"total_cost_usd"`
	} `json:"cost"`
	ContextWindow struct {
		UsedPercentage *float64 `json:"used_percentage"`
	} `json:"context_window"`
	RateLimits struct {
		FiveHour *Limit `json:"five_hour"`
		SevenDay *Limit `json:"seven_day"`
	} `json:"rate_limits"`
	PromptCache *PromptCache `json:"prompt_cache"`
}

type Limit struct {
	UsedPercentage *float64        `json:"used_percentage"`
	ResetsAt       json.RawMessage `json:"resets_at"`
}

type PromptCache struct {
	Warm            bool     `json:"warm"`
	CachingObserved bool     `json:"caching_observed"`
	TTL             string   `json:"ttl"`
	ExpiresAt       int64    `json:"expires_at"`
	HitRatio        *float64 `json:"hit_ratio"`
	RecacheIfCold   int64    `json:"recache_tokens_if_cold"`
}

// resetsAt reads resets_at as Unix seconds, Unix milliseconds or an ISO time.
// ok is false when it is missing or in a shape we do not know.
func (l *Limit) resetsAt() (time.Time, bool) {
	if l == nil || len(l.ResetsAt) == 0 || string(l.ResetsAt) == "null" {
		return time.Time{}, false
	}
	var s string
	if json.Unmarshal(l.ResetsAt, &s) != nil {
		s = string(l.ResetsAt)
	}
	if n, err := strconv.ParseFloat(s, 64); err == nil {
		if n > 1e12 {
			return time.UnixMilli(int64(n)), true
		}
		return time.Unix(int64(n), 0), true
	}
	t, err := time.Parse(time.RFC3339, s)
	return t, err == nil
}
