package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteM3UAndTXT(t *testing.T) {
	dir := t.TempDir()
	channels := []Channel{
		{ID: "A", Name: "甲,频道", Group: "g1", Logo: "http://x/a.png"},
		{ID: "B", Name: "乙", Group: "g2"},
	}
	lines := map[string][]*Stream{
		"A": {{ChannelID: "A", URL: "http://x/a.m3u8", UA: "UA \"quoted\"", Referer: "http://ref/", Weight: 5}},
		"B": {{ChannelID: "B", URL: "http://x/b.m3u8", Weight: 5}},
	}
	m3uPath := filepath.Join(dir, "live.m3u")
	if n, err := writeM3U(m3uPath, channels, lines, "http://epg/e.xml.gz"); err != nil || n != 2 {
		t.Fatalf("writeM3U n=%d err=%v", n, err)
	}
	raw, _ := os.ReadFile(m3uPath)
	m3u := string(raw)
	if !strings.Contains(m3u, `x-tvg-url="http://epg/e.xml.gz"`) {
		t.Errorf("missing epg header: %s", m3u)
	}
	if !strings.Contains(m3u, `tvg-id="A" tvg-name="甲,频道"`) || !strings.Contains(m3u, `http-user-agent="UA 'quoted'"`) {
		t.Errorf("m3u attrs wrong: %s", m3u)
	}
	if !strings.Contains(m3u, "#EXTINF:-1 tvg-id=\"A\" tvg-name=\"甲,频道\" tvg-logo=\"http://x/a.png\" group-title=\"g1\" http-user-agent=\"UA 'quoted'\" http-referrer=\"http://ref/\",甲,频道\nhttp://x/a.m3u8\n") {
		t.Errorf("m3u line wrong: %s", m3u)
	}

	txtPath := filepath.Join(dir, "live.txt")
	if n, err := writeTXT(txtPath, []string{"g2", "g1", "empty"}, channels, lines); err != nil || n != 2 {
		t.Fatalf("writeTXT n=%d err=%v", n, err)
	}
	raw, _ = os.ReadFile(txtPath)
	want := "g2,#genre#\n乙,http://x/b.m3u8\ng1,#genre#\n甲，频道,http://x/a.m3u8\n"
	if string(raw) != want {
		t.Errorf("txt = %q, want %q", raw, want)
	}
}
