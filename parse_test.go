package main

import (
	"testing"

	"golang.org/x/text/encoding/simplifiedchinese"
)

func TestParseM3U(t *testing.T) {
	src := "#EXTM3U x-tvg-url=\"a,b\"\n" +
		"#EXTINF:-1 tvg-id=\"CCTV1\" tvg-name=\"CCTV1\" tvg-logo=\"http://x/1.png\" group-title=\"央视,高清\" catchup-source=\"x?a=1,2\",CCTV-1 综合\n" +
		"#EXTVLCOPT:http-user-agent=MyUA\n" +
		"http://example.com/1.m3u8\n" +
		"#EXTINF:-1 group-title=\"卫视\",湖南卫视\n" +
		"rtp://239.1.1.1:5000\n" +
		"#EXTINF:-1,NoURL\n"
	es := ParseM3U(src)
	if len(es) != 2 {
		t.Fatalf("got %d entries: %+v", len(es), es)
	}
	if es[0].Name != "CCTV-1 综合" || es[0].Logo != "http://x/1.png" || es[0].UA != "MyUA" || es[0].Group != "央视,高清" {
		t.Errorf("entry0 = %+v", es[0])
	}
	if es[1].URL != "rtp://239.1.1.1:5000" || es[1].Group != "卫视" {
		t.Errorf("entry1 = %+v", es[1])
	}
}

func TestParseM3ULowercaseExtinf(t *testing.T) {
	src := "#extm3u\n#extinf:-1 tvg-id=\"CCTV1\" group-title=\"央视\",CCTV-1 综合\nhttp://example.com/1.m3u8\n"
	es := ParseM3U(src)
	if len(es) != 1 {
		t.Fatalf("got %d entries: %+v", len(es), es)
	}
	if es[0].Name != "CCTV-1 综合" || es[0].Group != "央视" {
		t.Errorf("entry = %+v", es[0])
	}
}

func TestParseM3UTvgNameFallback(t *testing.T) {
	src := "#EXTM3U\n#EXTINF:-1 tvg-name=\"CCTV-1 综合\" tvg-id=\"CCTV1\",\nhttp://example.com/1.m3u8\n"
	es := ParseM3U(src)
	if len(es) != 1 || es[0].Name != "CCTV-1 综合" {
		t.Fatalf("entries = %+v", es)
	}
}

func TestParseTXT(t *testing.T) {
	src := "央视频道,#genre#\nCCTV-1,http://a/1.m3u8#http://a/1b.m3u8\n湖南卫视,http://b/2.m3u8$线路1\n\n# comment\n卫视,#genre#\n浙江卫视,rtp://239.2.2.2:5000\n"
	es := ParseTXT(src)
	if len(es) != 4 {
		t.Fatalf("got %d: %+v", len(es), es)
	}
	if es[0].Group != "央视频道" || es[1].URL != "http://a/1b.m3u8" || es[2].URL != "http://b/2.m3u8" || es[3].Group != "卫视" {
		t.Errorf("entries = %+v", es)
	}
}

func TestDecodeTextGBK(t *testing.T) {
	raw, err := simplifiedchinese.GBK.NewEncoder().Bytes([]byte("湖南卫视,CCTV-1"))
	if err != nil {
		t.Fatal(err)
	}
	if got := decodeText(raw, "auto"); got != "湖南卫视,CCTV-1" {
		t.Errorf("auto gbk decode = %q", got)
	}
	if got := decodeText(raw, "gbk"); got != "湖南卫视,CCTV-1" {
		t.Errorf("explicit gbk decode = %q", got)
	}
	if got := decodeText([]byte("湖南卫视"), "auto"); got != "湖南卫视" {
		t.Errorf("utf8 decode = %q", got)
	}
}

func TestIsIPv6URL(t *testing.T) {
	if !isIPv6URL("http://[2409:8087:1a01:df::7005]:80/live.m3u8") {
		t.Error("v6 literal not detected")
	}
	if isIPv6URL("http://example.com/live.m3u8") {
		t.Error("hostname misdetected as v6")
	}
}
