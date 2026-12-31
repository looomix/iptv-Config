package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFirstSegmentURI(t *testing.T) {
	pl := "#EXTM3U\n#EXT-X-TARGETDURATION:5\n\n  #EXTINF:5,\nseg-1.ts\nseg-2.ts\n"
	if got := firstSegmentURI(pl); got != "seg-1.ts" {
		t.Errorf("firstSegmentURI = %q, want seg-1.ts", got)
	}
	if got := firstSegmentURI("#EXTM3U\n#EXT-X-ENDLIST\n"); got != "" {
		t.Errorf("firstSegmentURI(empty) = %q, want empty", got)
	}
}

func TestProbeHLSRelativeVariant(t *testing.T) {
	ts := append([]byte{0x47}, bytes.Repeat([]byte{0}, 187*2)...)
	mux := http.NewServeMux()
	mux.HandleFunc("/live/master.m3u8", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("#EXTM3U\n#EXT-X-STREAM-INF:BANDWIDTH=2000000,RESOLUTION=1280x720\nsub/index.m3u8\n"))
	})
	mux.HandleFunc("/live/sub/index.m3u8", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("#EXTM3U\n#EXT-X-TARGETDURATION:5\n#EXTINF:5.0,\nseg.ts\n"))
	})
	mux.HandleFunc("/live/sub/seg.ts", func(w http.ResponseWriter, r *http.Request) {
		w.Write(ts)
	})
	// If the segment were resolved against the master URL instead of the variant URL,
	// the probe would hit this path and fail.
	mux.HandleFunc("/live/seg.ts", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "wrong base url", http.StatusNotFound)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	res := Probe(context.Background(), srv.Client(), srv.URL+"/live/master.m3u8", "", "", 48)
	if !res.OK {
		t.Fatalf("probe failed: %+v", res)
	}
	if res.Kind != "hls" || res.Height != 720 {
		t.Errorf("kind=%q height=%d, want hls/720", res.Kind, res.Height)
	}
}

func TestProbeDirectTS(t *testing.T) {
	ts := append([]byte{0x47}, bytes.Repeat([]byte{0}, 187*2)...)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(ts)
	}))
	defer srv.Close()

	res := Probe(context.Background(), srv.Client(), srv.URL+"/direct.ts", "", "", 48)
	if !res.OK || res.Kind != "direct" {
		t.Fatalf("direct probe = %+v", res)
	}
}
