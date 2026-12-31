package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"flag"
	"io"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type feedResult struct {
	feed    Feed
	entries []RawEntry
	bytes   int
	err     error
}

func countOKFeeds(stats []FeedStat) int {
	n := 0
	for _, f := range stats {
		if f.OK {
			n++
		}
	}
	return n
}

func scoreStream(s *Stream, st *State) float64 {
	sc := float64(s.Weight) * 3
	if e, ok := st.Entries[s.URL]; ok {
		streak := e.OKStreak
		if streak > 5 {
			streak = 5
		}
		sc += float64(streak) * 4
	}
	ttfb := float64(s.Probe.TTFBMs)
	if ttfb > 3000 {
		ttfb = 3000
	}
	if ttfb > 0 {
		sc += (1 - ttfb/3000) * 12
	}
	sp := float64(s.Probe.SpeedKBps)
	if sp > 3000 {
		sp = 3000
	}
	if sp > 0 {
		sc += sp / 3000 * 8
	}
	switch {
	case s.Probe.Height >= 1080:
		sc += 5
	case s.Probe.Height >= 720:
		sc += 3
	case s.Probe.Height > 0:
		sc += 1
	}
	return sc
}

func main() {
	cfgDir := flag.String("config", ".", "directory with feeds.json, channels.json, epg.json, blacklist.txt")
	outDir := flag.String("out", "out", "output directory")
	// Probing is opt-in only: GitHub Actions runners are overseas and can't judge CN-only streams,
	// so by default the tool just collects, dedupes and publishes by source weight.
	probe := flag.Bool("probe", false, "probe stream URLs for liveness before publishing (off by default)")
	noEPG := flag.Bool("no-epg", false, "skip EPG generation")
	flag.Parse()
	log.SetFlags(log.Ltime)
	started := time.Now()
	now := time.Now().In(cst)

	var fc FeedsConfig
	if err := loadJSON(filepath.Join(*cfgDir, "feeds.json"), &fc); err != nil {
		log.Fatalf("load feeds.json: %v", err)
	}
	feedSource := loadFeeds(*cfgDir, &fc)
	log.Printf("loaded %d upstream feeds from %s", len(fc.Feeds), feedSource)
	fc.Settings = fc.Settings.withDefaults()
	var cc ChannelsConfig
	if err := loadJSON(filepath.Join(*cfgDir, "channels.json"), &cc); err != nil {
		log.Fatalf("load channels.json: %v", err)
	}
	if err := validateChannels(cc); err != nil {
		log.Fatalf("channels.json: %v", err)
	}
	var ec EPGConfig
	if err := loadJSON(filepath.Join(*cfgDir, "epg.json"), &ec); err != nil {
		log.Printf("load epg.json: %v (EPG will be skipped)", err)
	}
	blacklist := loadLines(filepath.Join(*cfgDir, "blacklist.txt"))
	norm := NewNormalizer(cc)
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		log.Fatalf("mkdir %s: %v", *outDir, err)
	}

	// ---------- 1. fetch upstream feeds ----------
	results := make([]feedResult, len(fc.Feeds))
	dlClient := newHTTPClient(90 * time.Second)
	var fwg sync.WaitGroup
	for i, f := range fc.Feeds {
		if !f.Enabled {
			continue
		}
		fwg.Add(1)
		go func(i int, f Feed) {
			defer fwg.Done()
			timeout := time.Duration(f.TimeoutMs) * time.Millisecond
			if timeout <= 0 {
				timeout = 30 * time.Second
			}
			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			defer cancel()
			body, _, _, _, err := fetchLimited(ctx, dlClient, f.URL, f.UA, "", 16*1024*1024)
			if err != nil {
				results[i] = feedResult{feed: f, err: err}
				return
			}
			text := decodeText(body, f.Encoding)
			format := strings.ToLower(f.Format)
			var entries []RawEntry
			if format == "txt" || (format != "m3u" && !strings.Contains(text, "#EXTM3U")) {
				entries = ParseTXT(text)
			} else {
				entries = ParseM3U(text)
			}
			for j := range entries {
				entries[j].FeedIPv6 = f.IPv6
			}
			results[i] = feedResult{feed: f, bytes: len(body), entries: entries}
		}(i, f)
	}
	fwg.Wait()
	sort.SliceStable(results, func(i, j int) bool { return results[i].feed.Weight > results[j].feed.Weight })

	// ---------- 2. normalize + dedupe ----------
	streams := map[string][]*Stream{}
	seen := map[string]bool{}
	channelLogo := map[string]string{}
	unmatched := map[string]int{}
	unmatchedTotal := 0
	skippedBlack, skippedNonHTTP := 0, 0
	var feedStats []FeedStat
	for _, r := range results {
		if !r.feed.Enabled {
			continue
		}
		fs := FeedStat{Name: r.feed.Name, URL: r.feed.URL, Weight: r.feed.Weight, OK: r.err == nil, Bytes: r.bytes, Entries: len(r.entries)}
		if r.err != nil {
			fs.Error = r.err.Error()
			log.Printf("feed %-22s FAILED: %v", r.feed.Name, r.err)
		} else {
			log.Printf("feed %-22s ok: %d bytes, %d entries", r.feed.Name, r.bytes, len(r.entries))
		}
		for _, e := range r.entries {
			if isBlacklisted(e.Name, e.Group, blacklist) {
				skippedBlack++
				continue
			}
			ch, ok := norm.Lookup(e.Name)
			if !ok {
				unmatched[strings.TrimSpace(e.Name)]++
				unmatchedTotal++
				continue
			}
			fs.Matched++
			u := strings.TrimSpace(e.URL)
			if !isHTTPURL(u) {
				skippedNonHTTP++
				continue
			}
			k := ch.ID + "\x00" + u
			if seen[k] {
				continue
			}
			seen[k] = true
			if channelLogo[ch.ID] == "" && e.Logo != "" {
				channelLogo[ch.ID] = e.Logo
			}
			streams[ch.ID] = append(streams[ch.ID], &Stream{
				ChannelID: ch.ID, URL: u, UA: e.UA, Referer: e.Referer,
				Feed: r.feed.Name, Weight: r.feed.Weight, IPv6: e.FeedIPv6 || isIPv6URL(u),
			})
		}
		feedStats = append(feedStats, fs)
	}

	// drop URLs that are mapped to too many different channels (placeholder / polluted sources)
	urlChannels := map[string]map[string]bool{}
	for cid, list := range streams {
		for _, s := range list {
			if urlChannels[s.URL] == nil {
				urlChannels[s.URL] = map[string]bool{}
			}
			urlChannels[s.URL][cid] = true
		}
	}
	skippedPolluted := 0
	for cid, list := range streams {
		kept := list[:0]
		for _, s := range list {
			if len(urlChannels[s.URL]) > 3 {
				skippedPolluted++
				continue
			}
			kept = append(kept, s)
		}
		streams[cid] = kept
	}

	// ---------- 3. candidates (+ optional probe) ----------
	maxCand := fc.Settings.MaxCandidatesPerChannel
	var targets []*Stream
	for _, list := range streams {
		// Stable sort: equal weights keep feeds.txt order, then playlist order.
		sort.SliceStable(list, func(i, j int) bool { return list[i].Weight > list[j].Weight })
		n := 0
		for _, s := range list {
			if n >= maxCand {
				break
			}
			targets = append(targets, s)
			n++
		}
	}
	state := loadState(filepath.Join(*outDir, "state.json"), fc.Settings.StateTTLHours)
	if !*probe {
		total := 0
		for _, list := range streams {
			for _, s := range list {
				s.Probe = ProbeResult{OK: true}
				total++
			}
		}
		log.Printf("probing disabled: keeping all %d deduped candidates ranked by source weight", total)
	} else {
		log.Printf("probing %d candidates (concurrency %d, timeout %dms)", len(targets), fc.Settings.ProbeConcurrency, fc.Settings.ProbeTimeoutMs)
		pclient := newHTTPClient(time.Duration(fc.Settings.ProbeTimeoutMs)*time.Millisecond + 3*time.Second)
		sem := make(chan struct{}, fc.Settings.ProbeConcurrency)
		probeCache := map[string]ProbeResult{}
		var mu sync.Mutex
		var wg sync.WaitGroup
		done := 0
		for _, s := range targets {
			s := s
			wg.Add(1)
			go func() {
				defer wg.Done()
				mu.Lock()
				res, hit := probeCache[s.URL]
				mu.Unlock()
				if !hit {
					sem <- struct{}{}
					ctx, cancel := context.WithTimeout(context.Background(), time.Duration(fc.Settings.ProbeTimeoutMs)*time.Millisecond)
					res = Probe(ctx, pclient, s.URL, s.UA, s.Referer, fc.Settings.ProbeReadKB)
					cancel()
					<-sem
					mu.Lock()
					if _, exists := probeCache[s.URL]; !exists {
						probeCache[s.URL] = res
					}
					mu.Unlock()
				}
				s.Probe = res
				s.Probed = true
				mu.Lock()
				done++
				if done%100 == 0 {
					log.Printf("  probed %d/%d", done, len(targets))
				}
				mu.Unlock()
			}()
		}
		wg.Wait()
		for _, s := range targets {
			if s.Probed {
				state.Record(s.URL, s.Probe.OK, s.Probe.TTFBMs, s.Probe.Err, now)
			}
		}
	}

	// ---------- 4. rank and select ----------
	mainLines := map[string][]*Stream{}
	ipv6Lines := map[string][]*Stream{}
	chStats := make([]ChannelStat, 0, len(cc.Channels))
	totals := Totals{
		ChannelsConfigured: len(cc.Channels),
		UnmatchedEntries:   unmatchedTotal,
		SkippedBlacklist:   skippedBlack,
		SkippedNonHTTP:     skippedNonHTTP,
		SkippedPolluted:    skippedPolluted,
	}
	for i := range cc.Channels {
		ch := &cc.Channels[i]
		if ch.Logo == "" && channelLogo[ch.ID] != "" {
			ch.Logo = channelLogo[ch.ID]
		}
		list := streams[ch.ID]
		cs := ChannelStat{ID: ch.ID, Name: ch.Name, Group: ch.Group, Candidates: len(list)}
		var oks []*Stream
		for _, s := range list {
			if s.Probed {
				cs.Probed++
				totals.Probed++
				if s.Probe.OK {
					cs.OK++
					totals.ProbeOK++
				}
			}
			if s.Probe.OK {
				if s.Probed {
					s.Score = scoreStream(s, state)
				} else {
					s.Score = float64(s.Weight)
				}
				oks = append(oks, s)
			}
		}
		sort.SliceStable(oks, func(a, b int) bool { return oks[a].Score > oks[b].Score })
		for _, s := range oks {
			if s.IPv6 {
				if len(ipv6Lines[ch.ID]) < fc.Settings.MaxLinesPerChannel {
					ipv6Lines[ch.ID] = append(ipv6Lines[ch.ID], s)
					cs.LinesIPv6++
				}
			} else if len(mainLines[ch.ID]) < fc.Settings.MaxLinesPerChannel {
				mainLines[ch.ID] = append(mainLines[ch.ID], s)
				cs.Lines++
			}
		}
		if cs.Lines > 0 {
			totals.ChannelsWithLines++
			totals.LinesMain += cs.Lines
			best := mainLines[ch.ID][0]
			cs.BestTTFBMs = best.Probe.TTFBMs
			cs.BestHeight = best.Probe.Height
		}
		totals.LinesIPv6 += cs.LinesIPv6
		chStats = append(chStats, cs)
	}
	// Never publish empty playlists over a previously good output branch: if every main line
	// vanished (all feeds failed, or a parser/regression bug), fail the run so Actions stops here.
	if totals.LinesMain == 0 {
		log.Fatalf("no main playlist lines generated (feeds ok: %d/%d) — refusing to overwrite outputs",
			countOKFeeds(feedStats), len(feedStats))
	}

	// ---------- 5. EPG ----------
	var epgStats []EPGStat
	var merged map[string][]Programme
	epgProgTotal := 0
	if !*noEPG && len(ec.Sources) > 0 {
		srcs := append([]EPGSource(nil), ec.Sources...)
		sort.SliceStable(srcs, func(i, j int) bool { return srcs[i].Priority > srcs[j].Priority })
		type epgRes struct {
			src   EPGSource
			progs map[string][]Programme
			total int
			bytes int
			err   error
		}
		res := make([]epgRes, len(srcs))
		epgClient := newHTTPClient(150 * time.Second)
		var wg sync.WaitGroup
		for i, so := range srcs {
			if !so.Enabled {
				res[i] = epgRes{src: so}
				continue
			}
			wg.Add(1)
			go func(i int, so EPGSource) {
				defer wg.Done()
				timeout := so.TimeoutSec
				if timeout <= 0 {
					timeout = 90
				}
				maxMB := so.MaxMB
				if maxMB <= 0 {
					maxMB = 32
				}
				ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
				defer cancel()
				body, _, _, _, err := fetchLimited(ctx, epgClient, so.URL, "", "", maxMB*1024*1024)
				if err != nil {
					res[i] = epgRes{src: so, bytes: len(body), err: err}
					return
				}
				var rd io.Reader = bytes.NewReader(body)
				if len(body) > 2 && body[0] == 0x1f && body[1] == 0x8b {
					zr, zerr := gzip.NewReader(bytes.NewReader(body))
					if zerr != nil {
						res[i] = epgRes{src: so, bytes: len(body), err: zerr}
						return
					}
					defer zr.Close()
					rd = zr
				}
				progs, total, perr := ParseXMLTV(rd, norm.ResolveName)
				res[i] = epgRes{src: so, progs: progs, total: total, bytes: len(body), err: perr}
			}(i, so)
		}
		wg.Wait()
		var sources []map[string][]Programme
		for _, r := range res {
			if !r.src.Enabled {
				continue
			}
			st := EPGStat{Name: r.src.Name, URL: r.src.URL, Priority: r.src.Priority, OK: r.err == nil, Bytes: r.bytes, Programmes: r.total}
			if r.err != nil {
				st.Error = r.err.Error()
				log.Printf("epg %-14s FAILED: %v", r.src.Name, r.err)
			} else {
				log.Printf("epg %-14s ok: %d bytes, %d programmes, %d canonical channels", r.src.Name, r.bytes, r.total, len(r.progs))
				sources = append(sources, r.progs)
			}
			epgStats = append(epgStats, st)
		}
		if len(sources) == 0 {
			log.Fatalf("all EPG sources failed (%d configured) — refusing to overwrite epg.xml.gz", len(srcs))
		}
		winStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, cst)
		winEnd := winStart.AddDate(0, 0, fc.Settings.EPGDays)
		merged = MergeEPG(cc.Channels, sources, winStart, winEnd)
		var werr error
		epgProgTotal, _, werr = writeEPGGzip(filepath.Join(*outDir, "epg.xml.gz"), cc.Channels, merged)
		if werr != nil {
			log.Fatalf("write epg.xml.gz: %v", werr)
		}
		if epgProgTotal == 0 {
			log.Fatalf("EPG merge produced 0 programmes from %d source(s) — refusing to overwrite epg.xml.gz", len(sources))
		}
		for i := range chStats {
			n := len(merged[chStats[i].ID])
			chStats[i].EPGProgrammes = n
			if n > 0 {
				totals.ChannelsWithEPG++
			}
		}
	}

	// ---------- 6. outputs ----------
	epgURL := fc.Settings.EPGURL
	liteLines := map[string][]*Stream{}
	for cid, l := range mainLines {
		if len(l) > 0 {
			liteLines[cid] = l[:1]
		}
	}
	if n, err := writeM3U(filepath.Join(*outDir, "live.m3u"), cc.Channels, mainLines, epgURL); err != nil {
		log.Fatalf("write live.m3u: %v", err)
	} else {
		log.Printf("wrote live.m3u (%d lines)", n)
	}
	if _, err := writeM3U(filepath.Join(*outDir, "live-lite.m3u"), cc.Channels, liteLines, epgURL); err != nil {
		log.Fatalf("write live-lite.m3u: %v", err)
	}
	if n, err := writeTXT(filepath.Join(*outDir, "live.txt"), norm.Groups(), cc.Channels, mainLines); err != nil {
		log.Fatalf("write live.txt: %v", err)
	} else {
		log.Printf("wrote live.txt (%d lines)", n)
	}
	if _, err := writeM3U(filepath.Join(*outDir, "ipv6.m3u"), cc.Channels, ipv6Lines, epgURL); err != nil {
		log.Fatalf("write ipv6.m3u: %v", err)
	}
	report := []ProbeReport{}
	for _, list := range streams {
		for _, s := range list {
			if !s.Probed {
				continue
			}
			report = append(report, ProbeReport{
				ChannelID: s.ChannelID, URL: s.URL, Feed: s.Feed, Probed: s.Probed, OK: s.Probe.OK,
				TTFBMs: s.Probe.TTFBMs, SpeedKBps: s.Probe.SpeedKBps, Height: s.Probe.Height, Kind: s.Probe.Kind, Error: s.Probe.Err,
			})
		}
	}
	sort.Slice(report, func(i, j int) bool {
		if report[i].ChannelID != report[j].ChannelID {
			return report[i].ChannelID < report[j].ChannelID
		}
		return report[i].URL < report[j].URL
	})
	if err := writeJSONFile(filepath.Join(*outDir, "probe.json"), report); err != nil {
		log.Fatalf("write probe.json: %v", err)
	}
	if err := writeJSONFile(filepath.Join(*outDir, "stats.json"), Stats{
		GeneratedAt: now.Format(time.RFC3339),
		Feeds:       feedStats,
		EPG:         epgStats,
		Totals:      totals,
		Channels:    chStats,
	}); err != nil {
		log.Fatalf("write stats.json: %v", err)
	}
	if err := writeJSONFile(filepath.Join(*outDir, "unmatched.json"), unmatched); err != nil {
		log.Fatalf("write unmatched.json: %v", err)
	}
	if err := state.Save(filepath.Join(*outDir, "state.json"), now); err != nil {
		log.Fatalf("write state.json: %v", err)
	}
	log.Printf("done in %s | channels %d/%d, main lines %d, ipv6 lines %d, epg programmes %d, epg channels %d, unmatched %d, blacklist %d, non-http %d, polluted %d",
		time.Since(started).Round(time.Second), totals.ChannelsWithLines, totals.ChannelsConfigured,
		totals.LinesMain, totals.LinesIPv6, epgProgTotal, totals.ChannelsWithEPG,
		totals.UnmatchedEntries, totals.SkippedBlacklist, totals.SkippedNonHTTP, totals.SkippedPolluted)
}
