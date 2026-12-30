package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ProbeResult is the outcome of validating one stream URL.
type ProbeResult struct {
	OK        bool
	TTFBMs    int
	SpeedKBps int
	Height    int
	Kind      string
	Err       string
}

const defaultPlayerUA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0 Safari/537.36"

var resolutionRe = regexp.MustCompile(`RESOLUTION=(\d+)x(\d+)`)

func newHTTPClient(timeout time.Duration) *http.Client {
	tr := &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		MaxIdleConns:        256,
		MaxIdleConnsPerHost: 8,
		IdleConnTimeout:     30 * time.Second,
	}
	return &http.Client{Transport: tr, Timeout: timeout}
}

// fetchLimited GETs rawurl and reads at most limit bytes, reporting TTFB and total elapsed time.
func fetchLimited(ctx context.Context, client *http.Client, rawurl, ua, referer string, limit int) (body []byte, ttfb time.Duration, elapsed time.Duration, status int, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawurl, nil)
	if err != nil {
		return nil, 0, 0, 0, err
	}
	if ua == "" {
		ua = defaultPlayerUA
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "*/*")
	if referer != "" {
		req.Header.Set("Referer", referer)
	}
	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, time.Since(start), 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, 0, time.Since(start), resp.StatusCode, fmt.Errorf("http %d", resp.StatusCode)
	}
	capHint := limit
	if capHint > 64*1024 {
		capHint = 64 * 1024
	}
	if capHint < 0 {
		capHint = 0
	}
	buf := make([]byte, 0, capHint)
	tmp := make([]byte, 16*1024)
	var first time.Time
	for len(buf) < limit {
		n, rerr := resp.Body.Read(tmp)
		if n > 0 {
			if first.IsZero() {
				first = time.Now()
			}
			rem := limit - len(buf)
			if n > rem {
				n = rem
			}
			buf = append(buf, tmp[:n]...)
		}
		if rerr != nil {
			if rerr == io.EOF {
				break
			}
			if len(buf) > 0 {
				break
			}
			return buf, 0, time.Since(start), resp.StatusCode, rerr
		}
	}
	if first.IsZero() {
		return buf, time.Since(start), time.Since(start), resp.StatusCode, errors.New("empty body")
	}
	return buf, first.Sub(start), time.Since(start), resp.StatusCode, nil
}

func firstSegmentURI(playlist string) string {
	for _, raw := range strings.Split(playlist, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "http://") || strings.HasPrefix(line, "https://") || strings.HasPrefix(line, "/") || strings.HasSuffix(line, ".ts") || strings.HasSuffix(line, ".m4s") || strings.Contains(line, "?") || strings.Contains(line, ".") {
			return line
		}
		return line
	}
	return ""
}

func resolveURL(base, ref string) string {
	r, err := url.Parse(strings.TrimSpace(ref))
	if err != nil {
		return ref
	}
	if r.IsAbs() {
		return r.String()
	}
	b, err := url.Parse(base)
	if err != nil {
		return ref
	}
	return b.ResolveReference(r).String()
}

func looksLikeMedia(b []byte) bool {
	if len(b) == 0 {
		return false
	}
	if b[0] == 0x47 { // MPEG-TS sync byte
		return true
	}
	head := b
	if len(head) > 128 {
		head = head[:128]
	}
	t := bytes.TrimSpace(head)
	if bytes.HasPrefix(t, []byte("#EXTM3U")) {
		return true
	}
	if bytes.HasPrefix(head, []byte("FLV")) {
		return true
	}
	if bytes.Contains(head, []byte("ftyp")) || bytes.Contains(head, []byte("styp")) || bytes.Contains(head, []byte("moof")) {
		return true
	}
	if bytes.HasPrefix(t, []byte("RIFF")) || bytes.HasPrefix(t, []byte("OggS")) || bytes.HasPrefix(head, []byte("ID3")) || bytes.HasPrefix(head, []byte("\xff\xfb")) {
		return true
	}
	return false
}

// Probe validates a stream URL: it must serve an HLS/m3u8 or a playable media fragment.
func Probe(ctx context.Context, client *http.Client, rawurl, ua, referer string, readKB int) ProbeResult {
	res := ProbeResult{}
	limit := readKB * 1024
	if limit <= 0 {
		limit = 48 * 1024
	}
	body, ttfb, elapsed, _, err := fetchLimited(ctx, client, rawurl, ua, referer, limit)
	if err != nil {
		res.Err = err.Error()
		return res
	}
	res.TTFBMs = int(ttfb.Milliseconds())
	trimmed := bytes.TrimLeft(bytes.TrimPrefix(body, []byte("\xef\xbb\xbf")), " \t\r\n")
	if bytes.HasPrefix(trimmed, []byte("#EXTM3U")) {
		res.Kind = "hls"
		playlist := string(body)
		if idx := strings.Index(playlist, "#EXT-X-STREAM-INF"); idx >= 0 {
			// master playlist: pick the variant with the highest resolution
			lines := strings.Split(playlist[idx:], "\n")
			bestH := -1
			bestURI := ""
			for i := 0; i < len(lines); i++ {
				if !strings.HasPrefix(strings.TrimSpace(lines[i]), "#EXT-X-STREAM-INF") {
					continue
				}
				h := 0
				if m := resolutionRe.FindStringSubmatch(lines[i]); m != nil {
					h, _ = strconv.Atoi(m[2])
				}
				j := i + 1
				for j < len(lines) && (strings.TrimSpace(lines[j]) == "" || strings.HasPrefix(strings.TrimSpace(lines[j]), "#")) {
					j++
				}
				if j < len(lines) {
					if bestURI == "" || h > bestH {
						bestH = h
						bestURI = strings.TrimSpace(lines[j])
					}
				}
				i = j
			}
			if bestURI == "" {
				res.Err = "empty master playlist"
				return res
			}
			if bestH > 0 {
				res.Height = bestH
			}
			variant := resolveURL(rawurl, bestURI)
			body2, ttfb2, elapsed2, _, verr := fetchLimited(ctx, client, variant, ua, referer, 256*1024)
			if verr != nil {
				res.Err = "variant: " + verr.Error()
				return res
			}
			res.TTFBMs = int(ttfb2.Milliseconds())
			elapsed = elapsed2
			body = body2
			playlist = string(body2)
		}
		seg := firstSegmentURI(playlist)
		if seg == "" {
			res.Err = "no segment in playlist"
			return res
		}
		segURL := resolveURL(rawurl, seg)
		segBody, segTTFB, segElapsed, _, serr := fetchLimited(ctx, client, segURL, ua, referer, 64*1024)
		if serr != nil {
			res.Err = "segment: " + serr.Error()
			return res
		}
		if len(segBody) < 188 {
			res.Err = fmt.Sprintf("segment too small (%d bytes)", len(segBody))
			return res
		}
		if !looksLikeMedia(segBody) {
			res.Err = "segment is not media"
			return res
		}
		res.OK = true
		res.TTFBMs = int(segTTFB.Milliseconds())
		if segElapsed > 0 {
			res.SpeedKBps = int(float64(len(segBody)) / 1024 / segElapsed.Seconds())
		}
		return res
	}
	// Non-playlist URL: direct TS / FLV / etc.
	if len(body) < 188 {
		res.Err = fmt.Sprintf("body too small (%d bytes)", len(body))
		return res
	}
	if looksLikeMedia(body) {
		res.OK = true
		res.Kind = "direct"
		if elapsed > 0 {
			res.SpeedKBps = int(float64(len(body)) / 1024 / elapsed.Seconds())
		}
		return res
	}
	res.Err = "unrecognized content"
	return res
}
