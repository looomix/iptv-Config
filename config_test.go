package main

import "testing"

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

func TestDeriveFeedName(t *testing.T) {
	cases := map[string]string{
		"https://raw.githubusercontent.com/suxuang/myIPTV/main/ipv4.m3u": "ipv4",
		"https://example.com/live.m3u8?x=1":                               "live",
		"https://example.com/":                                            "example.com",
	}
	for in, want := range cases {
		if got := deriveFeedName(in); got != want {
			t.Errorf("deriveFeedName(%q) = %q, want %q", in, got, want)
		}
	}
}
