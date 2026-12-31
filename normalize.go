package main

import (
	"regexp"
	"strings"
)

var (
	bracketRe   = regexp.MustCompile(`[\(（\[【「『][^\)）\]】」』]*[\)）\]】」』]`)
	cctvRe      = regexp.MustCompile(`^CCTV(\d{1,2})(\+|PLUS)?$`)
	cntvRe      = regexp.MustCompile(`^中央(\d{1,2})(?:套|台|频道)?$`)
	suffixNumRe = regexp.MustCompile(`(?:线路|源|线|备份|节点)\d*$`)
	sepRe       = strings.NewReplacer(" ", "", "\t", "", "-", "", "_", "", "·", "", "•", "", "—", "", "－", "", ".", "", ":", "", "：", "")
)

// tradSimp covers the traditional characters that show up in Chinese channel names.
var tradSimp = map[rune]rune{
	'衛': '卫', '視': '视', '臺': '台', '灣': '湾', '廣': '广', '東': '东', '華': '华', '鳳': '凤',
	'資': '资', '訊': '讯', '綜': '综', '藝': '艺', '劇': '剧', '場': '场', '動': '动', '畫': '画',
	'兒': '儿', '樂': '乐', '體': '体', '財': '财', '經': '经', '濟': '济', '軍': '军', '農': '农',
	'業': '业', '紀': '纪', '實': '实', '戲': '戏', '聞': '闻', '際': '际', '環': '环', '國': '国',
	'風': '风', '雲': '云', '電': '电', '網': '网', '絡': '络', '線': '线', '無': '无', '變': '变',
	'換': '换', '頻': '频', '門': '门', '娛': '娱', '賽': '赛', '車': '车', '馬': '马', '輪': '轮',
	'漁': '渔', '氣': '气', '預': '预', '報': '报', '遊': '游', '數': '数', '碼': '码', '證': '证',
	'務': '务', '銀': '银', '雜': '杂', '誌': '志', '圖': '图', '書': '书', '館': '馆', '鄉': '乡',
	'鎮': '镇', '縣': '县', '區': '区', '陽': '阳', '遼': '辽', '寧': '宁', '陝': '陕', '龍': '龙',
	'嶺': '岭', '慶': '庆', '漢': '汉', '廈': '厦', '蘇': '苏', '滬': '沪', '溫': '温', '貴': '贵',
	'肅': '肃', '壯': '壮', '團': '团', '邊': '边', '峽': '峡', '黃': '黄', '會': '会', '與': '与',
	'學': '学', '錄': '录', '話': '话', '點': '点', '聲': '声', '響': '响',
}

func tradToSimp(s string) string {
	return strings.Map(func(r rune) rune {
		if v, ok := tradSimp[r]; ok {
			return v
		}
		return r
	}, s)
}

// NormalizeKey converts a raw channel name into a comparison key.
func NormalizeKey(s string) string {
	s = strings.TrimSpace(strings.TrimPrefix(s, "\ufeff"))
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r == '\u3000':
			b.WriteRune(' ')
		case r >= 0xff01 && r <= 0xff5e: // full-width ASCII
			b.WriteRune(r - 0xfee0)
		default:
			b.WriteRune(r)
		}
	}
	s = b.String()
	s = tradToSimp(s)
	s = bracketRe.ReplaceAllString(s, "")
	s = strings.ToUpper(s)
	s = sepRe.Replace(s)
	return strings.TrimSpace(s)
}

// qualitySuffixes are stripped from the end of a name, longest first.
var qualitySuffixes = []string{
	"超高清", "高清", "超清", "标清", "蓝光", "原画", "流畅", "备用", "备份",
	"移动", "联通", "电信", "IPV6", "IPV4",
	"HEVC", "H265", "H264", "FHD", "UHD", "HD", "SD", "4K", "8K",
}

func stripQualityOnce(cur string) string {
	for _, suf := range qualitySuffixes {
		if len(cur) > len(suf) && strings.HasSuffix(cur, suf) {
			return cur[:len(cur)-len(suf)]
		}
	}
	if loc := suffixNumRe.FindStringIndex(cur); loc != nil && loc[0] > 0 {
		return cur[:loc[0]]
	}
	return cur
}

// Normalizer maps raw names (upstream names, EPG display-names) to canonical channel IDs.
type Normalizer struct {
	alias      map[string]string
	byID       map[string]Channel
	order      []string
	groupOrder []string
}

func NewNormalizer(cfg ChannelsConfig) *Normalizer {
	n := &Normalizer{
		alias:      map[string]string{},
		byID:       map[string]Channel{},
		groupOrder: append([]string(nil), cfg.GroupOrder...),
	}
	for _, ch := range cfg.Channels {
		n.byID[ch.ID] = ch
		n.order = append(n.order, ch.ID)
		names := append([]string{ch.ID, ch.Name, ch.EPGName}, ch.Aliases...)
		for _, a := range names {
			k := NormalizeKey(a)
			if k == "" {
				continue
			}
			if _, exists := n.alias[k]; !exists {
				n.alias[k] = ch.ID
			}
		}
	}
	return n
}

// Groups returns channel groups in channels.json group_order; any group used by a channel
// but missing from group_order is appended in first-appearance order.
func (n *Normalizer) Groups() []string {
	var out []string
	seen := map[string]bool{}
	add := func(g string) {
		if g != "" && !seen[g] {
			seen[g] = true
			out = append(out, g)
		}
	}
	for _, g := range n.groupOrder {
		add(g)
	}
	for _, id := range n.order {
		add(n.byID[id].Group)
	}
	return out
}

// Lookup resolves a raw channel name to a canonical Channel.
func (n *Normalizer) Lookup(raw string) (Channel, bool) {
	id, ok := n.ResolveName(raw)
	if !ok {
		return Channel{}, false
	}
	return n.byID[id], true
}

// ResolveName resolves a raw channel name to a canonical channel ID.
func (n *Normalizer) ResolveName(raw string) (string, bool) {
	k := NormalizeKey(raw)
	if k == "" {
		return "", false
	}
	if id, ok := n.alias[k]; ok {
		return id, true
	}
	cur := k
	for {
		next := stripQualityOnce(cur)
		if next == cur {
			break
		}
		cur = next
		if id, ok := n.alias[cur]; ok {
			return id, true
		}
	}
	if m := cctvRe.FindStringSubmatch(cur); m != nil {
		id := "CCTV" + m[1]
		if m[2] != "" {
			id += "+"
		}
		if _, ok := n.byID[id]; ok {
			return id, true
		}
	}
	if m := cntvRe.FindStringSubmatch(cur); m != nil {
		id := "CCTV" + m[1]
		if _, ok := n.byID[id]; ok {
			return id, true
		}
	}
	return "", false
}

func isBlacklisted(name, group string, words []string) bool {
	hay := name + " " + group
	for _, w := range words {
		if w != "" && strings.Contains(hay, w) {
			return true
		}
	}
	return false
}
