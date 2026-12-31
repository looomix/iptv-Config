package main

import (
	"bytes"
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

func loadJSON(filename string, v any) error {
	b, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("%s: %w", filename, err)
	}
	return nil
}

func loadLines(filename string) []string {
	b, err := os.ReadFile(filename)
	if err != nil {
		return nil
	}
	text := strings.TrimPrefix(string(b), "\ufeff")
	var out []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, line)
	}
	return out
}

// loadFeeds fills fc.Feeds from feeds.txt (preferred) or falls back to the feeds array in feeds.json.
// It returns the name of the source that was used, for logging.
func loadFeeds(dir string, fc *FeedsConfig) string {
	b, err := os.ReadFile(filepath.Join(dir, "feeds.txt"))
	if err != nil {
		return "feeds.json" // no feeds.txt: keep feeds.json feeds
	}
	fc.Feeds = parseFeedLines(string(b))
	return "feeds.txt"
}

// validateChannels checks master data integrity so mistakes fail the run instead of silently
// dropping or mis-mapping channels.
func validateChannels(cfg ChannelsConfig) error {
	if len(cfg.Channels) == 0 {
		return fmt.Errorf("no channels defined")
	}
	groupSet := make(map[string]bool, len(cfg.GroupOrder))
	for _, g := range cfg.GroupOrder {
		if g != "" {
			groupSet[g] = true
		}
	}
	seenID := make(map[string]bool, len(cfg.Channels))
	owner := make(map[string]string)
	for _, ch := range cfg.Channels {
		switch {
		case ch.ID == "":
			return fmt.Errorf("channel with empty id (name=%q)", ch.Name)
		case ch.Name == "":
			return fmt.Errorf("channel %q has empty name", ch.ID)
		case ch.Group == "":
			return fmt.Errorf("channel %q has empty group", ch.ID)
		}
		if seenID[ch.ID] {
			return fmt.Errorf("duplicate channel id %q", ch.ID)
		}
		seenID[ch.ID] = true
		if len(cfg.GroupOrder) > 0 && !groupSet[ch.Group] {
			return fmt.Errorf("channel %q uses group %q which is missing from group_order", ch.ID, ch.Group)
		}
		names := append([]string{ch.ID, ch.Name, ch.EPGName}, ch.Aliases...)
		for _, name := range names {
			k := NormalizeKey(name)
			if k == "" {
				continue
			}
			if prev, ok := owner[k]; ok && prev != ch.ID {
				return fmt.Errorf("channel %q name/alias %q collides with channel %q", ch.ID, name, prev)
			}
			owner[k] = ch.ID
		}
	}
	return nil
}

// splitFeedTokens splits a feeds.txt line on whitespace, keeping double-quoted values intact.
// Example: ua="Mozilla/5.0 (Windows NT 10.0)" stays one token (without the quotes).
func splitFeedTokens(line string) []string {
	var out []string
	var b strings.Builder
	inQuote := false
	for _, r := range line {
		switch {
		case r == '"':
			inQuote = !inQuote
		case (r == ' ' || r == '\t') && !inQuote:
			if b.Len() > 0 {
				out = append(out, b.String())
				b.Reset()
			}
		default:
			b.WriteRune(r)
		}
	}
	if b.Len() > 0 {
		out = append(out, b.String())
	}
	return out
}

// parseFeedLines parses feeds.txt. One upstream per line; blank lines and lines starting with "#" are ignored.
// Syntax: URL [name=NAME] [weight=N] [ipv6] [format=m3u|txt] [ua=UA] [encoding=gbk] [disabled]
// Only the URL is required; weight defaults to 5, format is sniffed, and token order is free.
// Values containing spaces (typically ua=) can be wrapped in double quotes: ua="Mozilla/5.0 ...".
func parseFeedLines(text string) []Feed {
	text = strings.TrimPrefix(text, "\ufeff")
	var out []Feed
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := Feed{Weight: 5, Enabled: true}
		for _, tok := range splitFeedTokens(line) {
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
