package main

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/parseai-yt/tokenhog/catalog"
)

func TestShareCodeLeavesOutKeep(t *testing.T) {
	cfg := catalog.C.Defaults
	cfg.Keep = "~/secret/statusline.sh --token abc"
	raw, err := base64.RawURLEncoding.DecodeString(shareCode(cfg))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "keep") || strings.Contains(string(raw), "secret") {
		t.Fatalf("share code carries the kept command: %s", raw)
	}
	if cfg.Keep == "" {
		t.Fatal("shareCode changed the caller's config")
	}
}
