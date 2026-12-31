package main

import (
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const sampleXML = `<?xml version="1.0" encoding="UTF-8"?>
<tv>
 <channel id="1"><display-name lang="zh">CCTV1</display-name></channel>
 <channel id="2"><display-name lang="zh">湖南卫视</display-name></channel>
 <channel id="99"><display-name lang="zh">不存在的台</display-name></channel>
 <programme start="20261230190000 +0800" stop="20261230193000 +0800" channel="1"><title lang="zh">新闻联播</title><desc lang="zh">desc</desc></programme>
 <programme start="20261230193000 +0800" stop="20261230200000 +0800" channel="1"><title>焦点访谈</title></programme>
 <programme start="20261230180000 +0800" stop="20261230210000 +0800" channel="2"><title>快乐大本营</title></programme>
 <programme start="20261230193000 +0800" stop="20261230200000 +0800" channel="99"><title>ghost</title></programme>
 <programme start="bad" stop="20261230200000 +0800" channel="1"><title>bad</title></programme>
</tv>`

func testResolver(raw string) (string, bool) {
	switch strings.TrimSpace(raw) {
	case "CCTV1", "CCTV-1":
		return "CCTV1", true
	case "湖南卫视":
		return "湖南卫视", true
	}
	return "", false
}

func TestParseXMLTV(t *testing.T) {
	got, total, err := ParseXMLTV(strings.NewReader(sampleXML), testResolver)
	if err != nil {
		t.Fatal(err)
	}
	if total != 4 {
		t.Errorf("total = %d, want 4", total)
	}
	if len(got["CCTV1"]) != 2 {
		t.Errorf("CCTV1 programmes = %d", len(got["CCTV1"]))
	}
	if len(got["湖南卫视"]) != 1 {
		t.Errorf("湖南 programmes = %d", len(got["湖南卫视"]))
	}
	if got["CCTV1"][0].Title != "新闻联播" || got["CCTV1"][0].Desc != "desc" {
		t.Errorf("p0 = %+v", got["CCTV1"][0])
	}
	if got["CCTV1"][0].Start.Location() != cst {
		t.Errorf("location = %v", got["CCTV1"][0].Start.Location())
	}
}

func TestMergeEPG(t *testing.T) {
	ch := []Channel{{ID: "CCTV1"}}
	base := time.Date(2026, 12, 30, 0, 0, 0, 0, cst)
	high := map[string][]Programme{"CCTV1": {
		{ChannelID: "CCTV1", Start: base.Add(19 * time.Hour), Stop: base.Add(19*time.Hour + 30*time.Minute), Title: "新闻联播"},
	}}
	low := map[string][]Programme{"CCTV1": {
		{ChannelID: "CCTV1", Start: base.Add(19 * time.Hour), Stop: base.Add(19*time.Hour + 30*time.Minute), Title: "LOW-DUP"},
		{ChannelID: "CCTV1", Start: base.Add(19*time.Hour + 30*time.Minute), Stop: base.Add(20 * time.Hour), Title: "焦点访谈-low"},
		{ChannelID: "CCTV1", Start: base.Add(-48 * time.Hour), Stop: base.Add(-47 * time.Hour), Title: "过期"},
	}}
	merged := MergeEPG(ch, []map[string][]Programme{high, low}, base, base.AddDate(0, 0, 2))
	ps := merged["CCTV1"]
	if len(ps) != 2 {
		t.Fatalf("got %d: %+v", len(ps), ps)
	}
	if ps[0].Title != "新闻联播" || ps[1].Title != "焦点访谈-low" {
		t.Errorf("titles = %q, %q", ps[0].Title, ps[1].Title)
	}
}

func TestWriteEPGGzip(t *testing.T) {
	base := time.Date(2026, 12, 30, 0, 0, 0, 0, cst)
	ch := []Channel{{ID: "CCTV1", Name: "CCTV-1 综合"}}
	merged := map[string][]Programme{"CCTV1": {{
		ChannelID: "CCTV1", Start: base.Add(19 * time.Hour), Stop: base.Add(19*time.Hour + 30*time.Minute), Title: "新闻联播 & <测试>",
	}}}
	path := filepath.Join(t.TempDir(), "epg.xml.gz")
	n, size, err := writeEPGGzip(path, ch, merged)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 || size <= 0 {
		t.Fatalf("n=%d size=%d", n, size)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	out, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	xml := string(out)
	for _, want := range []string{`<channel id="CCTV1">`, `channel="CCTV1"`, `start="20261230190000 +0800"`, `新闻联播 &amp; &lt;测试&gt;`} {
		if !strings.Contains(xml, want) {
			t.Errorf("EPG output missing %q", want)
		}
	}
}

func TestParseXMLTVTime(t *testing.T) {
	ts, ok := parseXMLTVTime("20261230190000 +0800")
	if !ok {
		t.Fatal("parse failed")
	}
	if ts.Format("2006-01-02 15:04") != "2026-12-30 19:00" {
		t.Errorf("got %s", ts.Format("2006-01-02 15:04"))
	}
}
