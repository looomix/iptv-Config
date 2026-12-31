package main

import "testing"

func loadTestNormalizer(t *testing.T) *Normalizer {
	t.Helper()
	var cc ChannelsConfig
	if err := loadJSON("channels.json", &cc); err != nil {
		t.Fatalf("load channels.json: %v", err)
	}
	return NewNormalizer(cc)
}

func TestResolveNames(t *testing.T) {
	n := loadTestNormalizer(t)
	cases := map[string]string{
		"CCTV-1": "CCTV1", "CCTV1": "CCTV1", "CCTV-1 综合": "CCTV1", "CCTV1综合": "CCTV1",
		"央视一套": "CCTV1", "CCTV-1高清": "CCTV1", "CCTV1 (1080p)": "CCTV1",
		"CCTV5+": "CCTV5PLUS", "CCTV-5+": "CCTV5PLUS", "CCTV5PLUS": "CCTV5PLUS",
		"CCTV-5+ 体育赛事": "CCTV5PLUS", "CCTV5+「移动」": "CCTV5PLUS",
		"CCTV4K": "CCTV4K", "CCTV-4K超高清": "CCTV4K",
		"CCTV13": "CCTV13", "CCTV-13 新闻": "CCTV13", "央视新闻": "CCTV13",
		"湖南卫视": "湖南卫视", "湖南卫视HD": "湖南卫视", "湖南卫视 (1080p)": "湖南卫视",
		"湖南卫视4K": "湖南卫视", "湖南卫视-备用": "湖南卫视", "湖南卫视 高清": "湖南卫视",
		"翡翠台HD": "翡翠台", "鳳凰衛視": "凤凰卫视", "凤凰中文": "凤凰卫视",
		"旅游卫视": "海南卫视", "海南卫视": "海南卫视",
		"CETV-1": "CETV1", "中国教育1台": "CETV1",
		"广东珠江": "珠江频道", "珠江频道": "珠江频道", "高尔夫·网球": "高尔夫网球",
		"炫动卡通": "哈哈炫动", "ＨＮ卫视线路2": "",
	}
	for in, want := range cases {
		got, ok := n.ResolveName(in)
		if want == "" {
			if ok {
				t.Errorf("ResolveName(%q) = %q, want no match", in, got)
			}
			continue
		}
		if !ok || got != want {
			t.Errorf("ResolveName(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "不存在的频道", "CCTV99", "更新时间"} {
		if got, ok := n.ResolveName(in); ok {
			t.Errorf("ResolveName(%q) = %q, want no match", in, got)
		}
	}
}

func TestResolveNameDeepSuffixes(t *testing.T) {
	n := loadTestNormalizer(t)
	// More than four stacked quality suffixes used to stop stripping too early.
	if got, ok := n.ResolveName("湖南卫视高清HD4K超清FHD"); !ok || got != "湖南卫视" {
		t.Errorf("deep suffix = %q, %v; want 湖南卫视", got, ok)
	}
}

func TestGroupsOrder(t *testing.T) {
	cfg := ChannelsConfig{
		GroupOrder: []string{"g2", "g1"},
		Channels: []Channel{
			{ID: "A", Name: "甲", Group: "g1"},
			{ID: "B", Name: "乙", Group: "g2"},
			{ID: "C", Name: "丙", Group: "g3"},
		},
	}
	got := NewNormalizer(cfg).Groups()
	want := []string{"g2", "g1", "g3"}
	if len(got) != len(want) {
		t.Fatalf("Groups() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Groups() = %v, want %v", got, want)
		}
	}
}

func TestNoAliasCollision(t *testing.T) {
	var cc ChannelsConfig
	if err := loadJSON("channels.json", &cc); err != nil {
		t.Fatal(err)
	}
	owner := map[string]string{}
	for _, ch := range cc.Channels {
		names := append([]string{ch.ID, ch.Name, ch.EPGName}, ch.Aliases...)
		for _, a := range names {
			k := NormalizeKey(a)
			if k == "" {
				continue
			}
			if prev, ok := owner[k]; ok && prev != ch.ID {
				t.Errorf("alias %q (%q) collides: %s vs %s", a, k, prev, ch.ID)
			}
			owner[k] = ch.ID
		}
	}
}
