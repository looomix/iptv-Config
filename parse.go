package main

import (
	"bytes"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
)

// RawEntry is one channel line parsed from an upstream feed.
type RawEntry struct {
	Name     string
	URL      string
	Group    string
	TvgID    string
	Logo     string
	UA       string
	Referer  string
	Feed     string
	Weight   int
	FeedIPv6 bool
}

var attrRe = regexp.MustCompile(`([A-Za-z0-9_-]+)="([^"]*)"`)

// decodeText converts a downloaded feed into UTF-8. Unknown/invalid input falls back to GBK.
func decodeText(b []byte, enc string) string {
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	switch strings.ToLower(enc) {
	case "gbk", "gb2312":
		if out, err := simplifiedchinese.GBK.NewDecoder().Bytes(b); err == nil {
			return string(out)
		}
	case "gb18030":
		if out, err := simplifiedchinese.GB18030.NewDecoder().Bytes(b); err == nil {
			return string(out)
		}
	case "utf-8", "utf8":
		return strings.ToValidUTF8(string(b), "")
	}
	if utf8.Valid(b) {
		return string(b)
	}
	if out, err := simplifiedchinese.GB18030.NewDecoder().Bytes(b); err == nil {
		return string(out)
	}
	return strings.ToValidUTF8(string(b), "")
}

func isStreamURL(u string) bool {
	l := strings.ToLower(strings.TrimSpace(u))
	for _, p := range []string{"http://", "https://", "rtp://", "rtmp://", "rtsp://", "udp://", "igmp://", "rtp6://"} {
		if strings.HasPrefix(l, p) {
			return true
		}
	}
	return false
}

func isHTTPURL(u string) bool {
	l := strings.ToLower(strings.TrimSpace(u))
	return strings.HasPrefix(l, "http://") || strings.HasPrefix(l, "https://")
}

// parseExtinf splits an #EXTINF line into attributes and the display name.
// The comma separator is searched outside double quotes because some attributes embed commas.
func parseExtinf(line string) (map[string]string, string) {
	body := strings.TrimSpace(strings.TrimPrefix(line, "#EXTINF:"))
	inQ := false
	idx := -1
	for i, r := range body {
		if r == '"' {
			inQ = !inQ
		} else if r == ',' && !inQ {
			idx = i
			break
		}
	}
	if idx < 0 {
		return map[string]string{}, strings.TrimSpace(body)
	}
	head, name := body[:idx], strings.TrimSpace(body[idx+1:])
	attrs := map[string]string{}
	for _, m := range attrRe.FindAllStringSubmatch(head, -1) {
		attrs[strings.ToLower(m[1])] = m[2]
	}
	return attrs, name
}

// ParseM3U parses an M3U/M3U8 playlist into raw entries.
func ParseM3U(text string) []RawEntry {
	var out []RawEntry
	var pending *RawEntry
	flush := func() {
		if pending != nil && pending.URL != "" && pending.Name != "" {
			out = append(out, *pending)
		}
		pending = nil
	}
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" {
			continue
		}
		up := strings.ToUpper(line)
		switch {
		case strings.HasPrefix(up, "#EXTINF"):
			flush()
			attrs, name := parseExtinf(line)
			pending = &RawEntry{
				Name:    name,
				Group:   attrs["group-title"],
				TvgID:   attrs["tvg-id"],
				Logo:    attrs["tvg-logo"],
				UA:      attrs["http-user-agent"],
				Referer: attrs["http-referrer"],
			}
		case strings.HasPrefix(up, "#EXTVLCOPT:"):
			if pending != nil {
				kv := strings.TrimSpace(line[len("#EXTVLCOPT:"):])
				lower := strings.ToLower(kv)
				if strings.HasPrefix(lower, "http-user-agent=") && pending.UA == "" {
					pending.UA = kv[len("http-user-agent="):]
				} else if strings.HasPrefix(lower, "http-referrer=") && pending.Referer == "" {
					pending.Referer = kv[len("http-referrer="):]
				}
			}
		case strings.HasPrefix(line, "#"):
			// other comments / playlist headers
		default:
			if pending != nil && pending.URL == "" && isStreamURL(line) {
				pending.URL = line
				flush()
			}
		}
	}
	flush()
	return out
}

// ParseTXT parses DIYP / 标准 txt playlists ("group,#genre#" + "name,url#url2").
func ParseTXT(text string) []RawEntry {
	var out []RawEntry
	group := ""
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		i := strings.Index(line, ",")
		if i <= 0 {
			continue
		}
		left := strings.TrimSpace(line[:i])
		right := strings.TrimSpace(line[i+1:])
		if strings.EqualFold(right, "#genre#") {
			group = left
			continue
		}
		if !strings.Contains(right, "://") {
			continue
		}
		for _, u := range strings.Split(right, "#") {
			u = strings.TrimSpace(u)
			if j := strings.Index(u, "$"); j > 0 {
				u = strings.TrimSpace(u[:j])
			}
			if isStreamURL(u) {
				out = append(out, RawEntry{Name: left, URL: u, Group: group})
			}
		}
	}
	return out
}

// isIPv6URL reports whether the URL host is a literal IPv6 address.
func isIPv6URL(u string) bool {
	i := strings.Index(u, "://")
	if i < 0 {
		return false
	}
	rest := u[i+3:]
	if j := strings.IndexAny(rest, "/?#"); j >= 0 {
		rest = rest[:j]
	}
	return strings.HasPrefix(rest, "[")
}

func canonicalURL(u string) string {
	u = strings.TrimSpace(u)
	return u
}
