package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Settings holds pipeline-wide tunables (feeds.json -> settings).
type Settings struct {
	EPGURL                  string `json:"epg_url"`
	MaxLinesPerChannel      int    `json:"max_lines_per_channel"`
	MaxCandidatesPerChannel int    `json:"max_candidates_per_channel"`
	ProbeConcurrency        int    `json:"probe_concurrency"`
	ProbeTimeoutMs          int    `json:"probe_timeout_ms"`
	ProbeReadKB             int    `json:"probe_read_kb"`
	EPGDays                 int    `json:"epg_days"`
	StateTTLHours           int    `json:"state_ttl_hours"`
}

func (s Settings) withDefaults() Settings {
	if s.MaxLinesPerChannel <= 0 {
		s.MaxLinesPerChannel = 3
	}
	if s.MaxCandidatesPerChannel <= 0 {
		s.MaxCandidatesPerChannel = 10
	}
	if s.ProbeConcurrency <= 0 {
		s.ProbeConcurrency = 48
	}
	if s.ProbeTimeoutMs <= 0 {
		s.ProbeTimeoutMs = 8000
	}
	if s.ProbeReadKB <= 0 {
		s.ProbeReadKB = 48
	}
	if s.EPGDays <= 0 {
		s.EPGDays = 2
	}
	if s.StateTTLHours <= 0 {
		s.StateTTLHours = 72
	}
	return s
}

// Feed is one upstream live playlist.
type Feed struct {
	Name      string `json:"name"`
	URL       string `json:"url"`
	Weight    int    `json:"weight"`
	Enabled   bool   `json:"enabled"`
	Format    string `json:"format"`   // m3u | txt (empty = sniff)
	UA        string `json:"ua"`       // optional request UA while downloading the feed
	Encoding  string `json:"encoding"` // auto | utf-8 | gbk | gb18030
	IPv6      bool   `json:"ipv6"`     // every stream in this feed is IPv6-only
	TimeoutMs int    `json:"timeout_ms"`
}

type FeedsConfig struct {
	Settings Settings `json:"settings"`
	Feeds    []Feed   `json:"feeds"`
}

// EPGSource is one upstream XMLTV feed.
type EPGSource struct {
	Name       string `json:"name"`
	URL        string `json:"url"`
	Priority   int    `json:"priority"`
	Enabled    bool   `json:"enabled"`
	TimeoutSec int    `json:"timeout_sec"`
	MaxMB      int    `json:"max_mb"`
}

type EPGConfig struct {
	Sources []EPGSource `json:"sources"`
}

// Channel is a canonical channel in our own master data.
type Channel struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Group   string   `json:"group"`
	Aliases []string `json:"aliases,omitempty"`
	Logo    string   `json:"logo,omitempty"`
	EPGName string   `json:"epg_name,omitempty"`
}

type ChannelsConfig struct {
	GroupOrder []string  `json:"group_order"`
	Channels   []Channel `json:"channels"`
}

func loadJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

func loadLines(path string) []string {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var out []string
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, line)
	}
	return out
}
