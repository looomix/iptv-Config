package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Stream is one candidate line for a canonical channel.
type Stream struct {
	ChannelID string
	URL       string
	UA        string
	Referer   string
	Feed      string
	Weight    int
	IPv6      bool
	Score     float64
	Probed    bool
	Probe     ProbeResult
}

type FeedStat struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	Weight  int    `json:"weight"`
	OK      bool   `json:"ok"`
	Bytes   int    `json:"bytes"`
	Entries int    `json:"entries"`
	Matched int    `json:"matched"`
	Error   string `json:"error,omitempty"`
}

type EPGStat struct {
	Name       string `json:"name"`
	URL        string `json:"url"`
	Priority   int    `json:"priority"`
	OK         bool   `json:"ok"`
	Bytes      int    `json:"bytes"`
	Programmes int    `json:"programmes_total"`
	Error      string `json:"error,omitempty"`
}

type ChannelStat struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Group         string `json:"group"`
	Candidates    int    `json:"candidates"`
	Probed        int    `json:"probed"`
	OK            int    `json:"ok"`
	Lines         int    `json:"lines"`
	LinesIPv6     int    `json:"lines_ipv6"`
	BestTTFBMs    int    `json:"best_ttfb_ms,omitempty"`
	BestHeight    int    `json:"best_height,omitempty"`
	EPGProgrammes int    `json:"epg_programmes,omitempty"`
}

type ProbeReport struct {
	ChannelID string `json:"channel_id"`
	URL       string `json:"url"`
	Feed      string `json:"feed"`
	Probed    bool   `json:"probed"`
	OK        bool   `json:"ok"`
	TTFBMs    int    `json:"ttfb_ms,omitempty"`
	SpeedKBps int    `json:"speed_kbps,omitempty"`
	Height    int    `json:"height,omitempty"`
	Kind      string `json:"kind,omitempty"`
	Error     string `json:"error,omitempty"`
}

type Totals struct {
	ChannelsConfigured int `json:"channels_configured"`
	ChannelsWithLines  int `json:"channels_with_lines"`
	ChannelsWithEPG    int `json:"channels_with_epg"`
	LinesMain          int `json:"lines_main"`
	LinesIPv6          int `json:"lines_ipv6"`
	Probed             int `json:"probed"`
	ProbeOK            int `json:"probe_ok"`
	UnmatchedEntries   int `json:"unmatched_entries"`
	SkippedBlacklist   int `json:"skipped_blacklist"`
	SkippedNonHTTP     int `json:"skipped_non_http"`
	SkippedPolluted    int `json:"skipped_polluted"`
}

type Stats struct {
	GeneratedAt string        `json:"generated_at"`
	Feeds       []FeedStat    `json:"feeds"`
	EPG         []EPGStat     `json:"epg"`
	Totals      Totals        `json:"totals"`
	Channels    []ChannelStat `json:"channels"`
}

func escAttr(s string) string {
	s = strings.ReplaceAll(s, "\"", "'")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}

// oneLine flattens newlines so a single channel name can never split a playlist line.
func oneLine(s string) string {
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.TrimSpace(s)
}

// txtSafeName keeps a DIYP line intact: the channel name is the part before the first comma.
func txtSafeName(s string) string {
	s = oneLine(s)
	s = strings.ReplaceAll(s, ",", "，")
	if s == "" {
		s = "未命名频道"
	}
	return s
}

// writeM3U writes a playlist with tvg-id/tvg-name/tvg-logo/group-title attributes.
func writeM3U(path string, channels []Channel, lines map[string][]*Stream, epgURL string) (int, error) {
	var b strings.Builder
	if epgURL != "" {
		epg := escAttr(epgURL)
		fmt.Fprintf(&b, "#EXTM3U x-tvg-url=\"%s\" url-tvg=\"%s\"\n", epg, epg)
	} else {
		b.WriteString("#EXTM3U\n")
	}
	count := 0
	for _, ch := range channels {
		display := oneLine(ch.Name)
		if display == "" {
			display = ch.ID
		}
		for _, s := range lines[ch.ID] {
			attrs := fmt.Sprintf(`tvg-id="%s" tvg-name="%s" tvg-logo="%s" group-title="%s"`,
				escAttr(ch.ID), escAttr(ch.Name), escAttr(ch.Logo), escAttr(ch.Group))
			if s.UA != "" {
				attrs += fmt.Sprintf(` http-user-agent="%s"`, escAttr(s.UA))
			}
			if s.Referer != "" {
				attrs += fmt.Sprintf(` http-referrer="%s"`, escAttr(s.Referer))
			}
			fmt.Fprintf(&b, "#EXTINF:-1 %s,%s\n%s\n", attrs, display, s.URL)
			count++
		}
	}
	return count, os.WriteFile(path, []byte(b.String()), 0o644)
}

// writeTXT writes a DIYP-compatible playlist grouped by "group,#genre#".
func writeTXT(path string, groups []string, channels []Channel, lines map[string][]*Stream) (int, error) {
	var b strings.Builder
	count := 0
	for _, g := range groups {
		wroteGroup := false
		for _, ch := range channels {
			if ch.Group != g {
				continue
			}
			for _, s := range lines[ch.ID] {
				if !wroteGroup {
					fmt.Fprintf(&b, "%s,#genre#\n", txtSafeName(g))
					wroteGroup = true
				}
				fmt.Fprintf(&b, "%s,%s\n", txtSafeName(ch.Name), s.URL)
				count++
			}
		}
	}
	return count, os.WriteFile(path, []byte(b.String()), 0o644)
}

func writeJSONFile(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}
