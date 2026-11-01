package nodep

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// A path that freezes after 16 KB (what Russian DPI does to suspicious
// flows) must fail a GET ping, while a HEAD ping still passes it.
func TestGetPingCatchesAStallAfter16KB(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "32768")
		if r.Method == http.MethodHead {
			return
		}
		w.Write([]byte(strings.Repeat("x", 16*1024)))
		w.(http.Flusher).Flush()
		select {
		case <-r.Context().Done():
		case <-time.After(10 * time.Second):
		}
	}))
	defer srv.Close()

	if _, err := MeasureTimingWith(2, srv.URL, "", "HEAD", 0); err != nil {
		t.Fatalf("HEAD should pass a stalling path: %v", err)
	}
	timing, err := MeasureTimingWith(2, srv.URL, "", "GET", 32*1024)
	if err == nil {
		t.Fatalf("GET passed a path that stalls after 16 KB")
	}
	if timing.FirstByte != PingDelayTimeout || timing.Total != PingDelayTimeout {
		t.Fatalf("want timeout code %d, got %+v (%v)", PingDelayTimeout, timing, err)
	}
}

// A full body passes; a short one fails on minBytes; the body is not gzip'ed.
func TestGetPingReadsTheWholeUncompressedBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept-Encoding") != "" {
			t.Errorf("GET ping asked for compression: %q", r.Header.Get("Accept-Encoding"))
		}
		w.Write([]byte(strings.Repeat("x", 32*1024)))
	}))
	defer srv.Close()

	if _, err := MeasureTimingWith(2, srv.URL, "", "GET", 32*1024); err != nil {
		t.Fatalf("full body failed: %v", err)
	}
	if _, err := MeasureTimingWith(2, srv.URL, "", "GET", 64*1024); err == nil {
		t.Fatalf("short body passed minBytes")
	}
}

// The first byte comes before the last: a body that trickles in shows a
// small FirstByte and a Total that includes the trickle.
func TestGetPingSplitsFirstByteFromTotal(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "32768")
		w.Write([]byte(strings.Repeat("x", 16*1024)))
		w.(http.Flusher).Flush()
		time.Sleep(300 * time.Millisecond)
		w.Write([]byte(strings.Repeat("x", 16*1024)))
	}))
	defer srv.Close()

	timing, err := MeasureTimingWith(2, srv.URL, "", "GET", 32*1024)
	if err != nil {
		t.Fatalf("download failed: %v", err)
	}
	if timing.FirstByte >= 300 || timing.Total < 300 || timing.FirstByte > timing.Total {
		t.Fatalf("want first byte < 300 ms <= total, got %+v", timing)
	}
}
