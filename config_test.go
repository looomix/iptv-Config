package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseFeedLines(t *testing.T) {
	src := `# comment line
   
https://example.com/a.m3u
https://example.com/b.m3u name=bee weight=9
weight=7 ipv6 format=txt https://example.com/c.txt ua=MyUA encoding=gbk
https://example.com/d.m3u disabled
not-a-url weight=3
`
	feeds := parseFeedLines(src)
	if len(feeds) != 4 {
		t.Fatalf("got %d feeds: %+v", len(feeds), feeds)
	}
	if feeds[0].URL != "https://example.com/a.m3u" || feeds[0].Weight != 5 || !feeds[0].Enabled || feeds[0].Name == "" {
		t.Errorf("feed0 = %+v", feeds[0])
	}
	if feeds[1].Name != "bee" || feeds[1].Weight != 9 || !feeds[1].Enabled {
		t.Errorf("feed1 = %+v", feeds[1])
	}
	f := feeds[2]
	if f.URL != "https://example.com/c.txt" || f.Weight != 7 || !f.IPv6 || f.Format != "txt" || f.UA != "MyUA" || f.Encoding != "gbk" || f.Name != "c" {
		t.Errorf("feed2 = %+v", f)
	}
	if feeds[3].Enabled {
		t.Errorf("feed3 should be disabled: %+v", feeds[3])
	}
}

func TestParseFeedLinesQuotedAndBOM(t *testing.T) {
	src := "\ufeffhttps://example.com/a.m3u name=a ua=\"Mozilla/5.0 (Windows NT 10.0; Win64; x64)\" weight=8\n" +
		"https://example.com/b.m3u name=\"two words\"\n"
	feeds := parseFeedLines(src)
	if len(feeds) != 2 {
		t.Fatalf("got %d feeds: %+v", len(feeds), feeds)
	}
	if feeds[0].URL != "https://example.com/a.m3u" || feeds[0].UA != "Mozilla/5.0 (Windows NT 10.0; Win64; x64)" || feeds[0].Weight != 8 || feeds[0].Name != "a" {
		t.Errorf("feed0 = %+v", feeds[0])
	}
	if feeds[1].Name != "two words" {
		t.Errorf("feed1 = %+v", feeds[1])
	}
}

func TestLoadFeedsSource(t *testing.T) {
	dir := t.TempDir()
	var fc FeedsConfig
	fc.Feeds = []Feed{{Name: "fallback", URL: "https://example.com/f.json", Enabled: true}}
	if got := loadFeeds(dir, &fc); got != "feeds.json" || len(fc.Feeds) != 1 || fc.Feeds[0].Name != "fallback" {
		t.Fatalf("fallback: source=%q feeds=%+v", got, fc.Feeds)
	}
	if err := os.WriteFile(filepath.Join(dir, "feeds.txt"), []byte("https://example.com/a.m3u name=a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := loadFeeds(dir, &fc); got != "feeds.txt" || len(fc.Feeds) != 1 || fc.Feeds[0].Name != "a" {
		t.Fatalf("feeds.txt: source=%q feeds=%+v", got, fc.Feeds)
	}
}

func TestValidateChannels(t *testing.T) {
	ok := ChannelsConfig{
		GroupOrder: []string{"g1"},
		Channels:   []Channel{{ID: "A", Name: "甲", Group: "g1", EPGName: "甲台", Aliases: []string{"甲一"}}},
	}
	if err := validateChannels(ok); err != nil {
		t.Errorf("valid config rejected: %v", err)
	}
	cases := map[string]ChannelsConfig{
		"empty":           {},
		"dup id":          {GroupOrder: []string{"g1"}, Channels: []Channel{{ID: "A", Name: "甲", Group: "g1"}, {ID: "A", Name: "乙", Group: "g1"}}},
		"unknown group":   {GroupOrder: []string{"g1"}, Channels: []Channel{{ID: "A", Name: "甲", Group: "g2"}}},
		"alias collision": {GroupOrder: []string{"g1"}, Channels: []Channel{{ID: "A", Name: "甲", Group: "g1"}, {ID: "B", Name: "乙", Group: "g1", Aliases: []string{"甲"}}}},
		"empty name":      {GroupOrder: []string{"g1"}, Channels: []Channel{{ID: "A", Group: "g1"}}},
	}
	for name, cfg := range cases {
		if err := validateChannels(cfg); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
	// epg_name and aliases may collide within the same channel.
	same := ChannelsConfig{GroupOrder: []string{"g1"}, Channels: []Channel{{ID: "A", Name: "甲", Group: "g1", EPGName: "甲", Aliases: []string{"甲"}}}}
	if err := validateChannels(same); err != nil {
		t.Errorf("same-channel aliases rejected: %v", err)
	}
}

func TestDeriveFeedName(t *testing.T) {
	cases := map[string]string{
		"https://raw.githubusercontent.com/suxuang/myIPTV/main/ipv4.m3u": "ipv4",
		"https://example.com/live.m3u8?x=1":                              "live",
		"https://example.com/":                                           "example.com",
	}
	for in, want := range cases {
		if got := deriveFeedName(in); got != want {
			t.Errorf("deriveFeedName(%q) = %q, want %q", in, got, want)
		}
	}
}
