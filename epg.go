package main

import (
	"compress/gzip"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
)

// cst is the timezone used for all XMLTV output (Asia/Shanghai, no DST).
var cst = time.FixedZone("CST", 8*3600)

// Programme is one EPG entry mapped onto a canonical channel ID.
type Programme struct {
	ChannelID string
	Start     time.Time
	Stop      time.Time
	Title     string
	Desc      string
}

type xmltvChannel struct {
	ID      string `xml:"id,attr"`
	Display []struct {
		Lang string `xml:"lang,attr"`
		Name string `xml:",chardata"`
	} `xml:"display-name"`
}

type xmltvProgramme struct {
	Start   string `xml:"start,attr"`
	Stop    string `xml:"stop,attr"`
	Channel string `xml:"channel,attr"`
	Title   string `xml:"title"`
	Desc    string `xml:"desc"`
}

// parseXMLTVTime parses "20060102150405 +0800" style timestamps.
func parseXMLTVTime(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if len(s) < 14 {
		return time.Time{}, false
	}
	datePart := s[:14]
	loc := cst
	rest := strings.TrimSpace(s[14:])
	if rest != "" {
		rest = strings.ReplaceAll(rest, ":", "")
		if off, err := time.Parse("-0700", rest); err == nil {
			_, secs := off.Zone()
			loc = time.FixedZone("", secs)
		}
	}
	t, err := time.ParseInLocation("20060102150405", datePart, loc)
	if err != nil {
		return time.Time{}, false
	}
	return t.In(cst), true
}

// ParseXMLTV reads an XMLTV stream, resolves channel display-names to canonical IDs
// and returns programmes grouped by canonical channel ID.
func ParseXMLTV(r io.Reader, resolve func(string) (string, bool)) (map[string][]Programme, int, error) {
	dec := xml.NewDecoder(r)
	dec.Strict = false
	dec.CharsetReader = func(charset string, input io.Reader) (io.Reader, error) {
		switch strings.ToLower(charset) {
		case "gb2312", "gbk", "gb18030":
			return simplifiedchinese.GB18030.NewDecoder().Reader(input), nil
		}
		return input, nil
	}
	epgToCanon := map[string]string{}
	type rawProg struct {
		ch string
		p  Programme
	}
	var raw []rawProg
	total := 0
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			if len(epgToCanon) > 0 || total > 0 {
				// keep whatever was decoded before a truncated tail
				break
			}
			return nil, 0, err
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch se.Name.Local {
		case "channel":
			var c xmltvChannel
			if derr := dec.DecodeElement(&c, &se); derr != nil {
				continue
			}
			for _, d := range c.Display {
				if id, ok := resolve(strings.TrimSpace(d.Name)); ok {
					epgToCanon[c.ID] = id
					break
				}
			}
		case "programme":
			var p xmltvProgramme
			if derr := dec.DecodeElement(&p, &se); derr != nil {
				continue
			}
			st, ok1 := parseXMLTVTime(p.Start)
			sp, ok2 := parseXMLTVTime(p.Stop)
			if !ok1 || !ok2 || !sp.After(st) {
				continue
			}
			title := strings.TrimSpace(p.Title)
			if title == "" {
				continue
			}
			total++
			raw = append(raw, rawProg{ch: p.Channel, p: Programme{Start: st, Stop: sp, Title: title, Desc: strings.TrimSpace(p.Desc)}})
		}
	}
	out := map[string][]Programme{}
	for _, rp := range raw {
		cid, ok := epgToCanon[rp.ch]
		if !ok {
			continue
		}
		p := rp.p
		p.ChannelID = cid
		out[cid] = append(out[cid], p)
	}
	return out, total, nil
}

type interval struct{ s, e time.Time }

func overlapDur(aStart, aEnd, bStart, bEnd time.Time) time.Duration {
	s := aStart
	if bStart.After(s) {
		s = bStart
	}
	e := aEnd
	if bEnd.Before(e) {
		e = bEnd
	}
	if e.After(s) {
		return e.Sub(s)
	}
	return 0
}

func addInterval(list []interval, iv interval) []interval {
	list = append(list, iv)
	sort.Slice(list, func(i, j int) bool { return list[i].s.Before(list[j].s) })
	merged := list[:0]
	for _, x := range list {
		if n := len(merged); n > 0 && !x.s.After(merged[n-1].e) {
			if x.e.After(merged[n-1].e) {
				merged[n-1].e = x.e
			}
			continue
		}
		merged = append(merged, x)
	}
	return merged
}

// MergeEPG merges sources (already ordered by priority, highest first).
// Higher-priority programmes win; lower-priority ones only fill the gaps.
func MergeEPG(channels []Channel, sources []map[string][]Programme, winStart, winEnd time.Time) map[string][]Programme {
	out := map[string][]Programme{}
	for _, ch := range channels {
		var accepted []Programme
		var covered []interval
		for _, src := range sources {
			for _, p := range src[ch.ID] {
				st, sp := p.Start, p.Stop
				if !sp.After(winStart) || !st.Before(winEnd) {
					continue
				}
				if st.Before(winStart) {
					st = winStart
				}
				if sp.After(winEnd) {
					sp = winEnd
				}
				if !sp.After(st) {
					continue
				}
				dur := sp.Sub(st)
				var ov time.Duration
				for _, iv := range covered {
					ov += overlapDur(st, sp, iv.s, iv.e)
				}
				if ov*2 >= dur {
					continue
				}
				accepted = append(accepted, Programme{ChannelID: ch.ID, Start: st, Stop: sp, Title: p.Title, Desc: p.Desc})
				covered = addInterval(covered, interval{st, sp})
			}
		}
		sort.SliceStable(accepted, func(i, j int) bool { return accepted[i].Start.Before(accepted[j].Start) })
		var cleaned []Programme
		for _, p := range accepted {
			if n := len(cleaned); n > 0 && p.Start.Before(cleaned[n-1].Stop) {
				if !p.Stop.After(cleaned[n-1].Stop) {
					continue
				}
				p.Start = cleaned[n-1].Stop
			}
			if p.Stop.Sub(p.Start) >= time.Minute {
				cleaned = append(cleaned, p)
			}
		}
		if len(cleaned) > 0 {
			out[ch.ID] = cleaned
		}
	}
	return out
}

func xmlEscape(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func writeXMLTV(w io.Writer, channels []Channel, merged map[string][]Programme) (int, error) {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<!DOCTYPE tv SYSTEM "xmltv.dtd">` + "\n")
	b.WriteString(`<tv generator-info-name="iptv-hub">` + "\n")
	progCount := 0
	for _, ch := range channels {
		progs := merged[ch.ID]
		if len(progs) == 0 {
			continue
		}
		fmt.Fprintf(&b, "  <channel id=\"%s\">\n", xmlEscape(ch.ID))
		fmt.Fprintf(&b, "    <display-name lang=\"zh\">%s</display-name>\n", xmlEscape(ch.Name))
		b.WriteString("  </channel>\n")
	}
	for _, ch := range channels {
		for _, p := range merged[ch.ID] {
			progCount++
			fmt.Fprintf(&b, "  <programme start=\"%s\" stop=\"%s\" channel=\"%s\">\n",
				p.Start.In(cst).Format("20060102150405 -0700"),
				p.Stop.In(cst).Format("20060102150405 -0700"),
				xmlEscape(ch.ID))
			fmt.Fprintf(&b, "    <title lang=\"zh\">%s</title>\n", xmlEscape(p.Title))
			if p.Desc != "" {
				fmt.Fprintf(&b, "    <desc lang=\"zh\">%s</desc>\n", xmlEscape(p.Desc))
			}
			b.WriteString("  </programme>\n")
		}
	}
	b.WriteString("</tv>\n")
	if _, err := io.WriteString(w, b.String()); err != nil {
		return 0, err
	}
	return progCount, nil
}

func writeEPGGzip(path string, channels []Channel, merged map[string][]Programme) (int, int64, error) {
	f, err := os.Create(path)
	if err != nil {
		return 0, 0, err
	}
	zw, err := gzip.NewWriterLevel(f, gzip.BestCompression)
	if err != nil {
		f.Close()
		os.Remove(path)
		return 0, 0, err
	}
	n, werr := writeXMLTV(zw, channels, merged)
	if cerr := zw.Close(); werr == nil {
		werr = cerr
	}
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		os.Remove(path)
		return 0, 0, werr
	}
	st, err := os.Stat(path)
	if err != nil {
		return n, 0, err
	}
	return n, st.Size(), nil
}
