package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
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

// loadFeeds fills fc.Feeds from feeds.txt (preferred) or falls back to the feeds array in feeds.json.
func loadFeeds(dir string, fc *FeedsConfig) error {
	b, err := os.ReadFile(filepath.Join(dir, "feeds.txt"))
	if err != nil {
		return nil // no feeds.txt: keep feeds.json feeds
	}
	fc.Feeds = parseFeedLines(string(b))
	return nil
}

// parseFeedLines parses feeds.txt. One upstream per line; blank lines and lines starting with "#" are ignored.
// Syntax: URL [name=NAME] [weight=N] [ipv6] [format=m3u|txt] [ua=UA] [encoding=gbk] [disabled]
// Only the URL is required; weight defaults to 5, format is sniffed, and token order is free.
func parseFeedLines(text string) []Feed {
	var out []Feed
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := Feed{Weight: 5, Enabled: true}
		for _, tok := range strings.Fields(line) {
			lower := strings.ToLower(tok)
			switch {
			case f.URL == "" && (strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://")):
				f.URL = tok
			case lower == "ipv6":
				f.IPv6 = true
			case lower == "disabled":
				f.Enabled = false
			case strings.HasPrefix(lower, "weight="):
				if n, err := strconv.Atoi(tok[len("weight="):]); err == nil {
					f.Weight = n
				}
			case strings.HasPrefix(lower, "name="):
				f.Name = tok[len("name="):]
			case strings.HasPrefix(lower, "format="):
				f.Format = strings.ToLower(tok[len("format="):])
			case strings.HasPrefix(lower, "ua="):
				f.UA = tok[len("ua="):]
			case strings.HasPrefix(lower, "encoding="):
				f.Encoding = strings.ToLower(tok[len("encoding="):])
			}
		}
		if f.URL == "" {
			continue
		}
		if f.Name == "" {
			f.Name = deriveFeedName(f.URL)
		}
		out = append(out, f)
	}
	return out
}

// deriveFeedName builds a readable feed name from a URL (its last path segment without extension, or the host).
func deriveFeedName(rawurl string) string {
	u, err := url.Parse(rawurl)
	if err != nil || u.Host == "" {
		return rawurl
	}
	last := path.Base(strings.TrimSuffix(u.Path, "/"))
	last = strings.TrimSuffix(last, path.Ext(last))
	if last == "" || last == "." || last == "/" {
		return u.Hostname()
	}
	return last
}
